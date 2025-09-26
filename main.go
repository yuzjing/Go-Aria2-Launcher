package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/getlantern/systray"
)

// windows API
var (
	user32               *syscall.DLL
	procFindWindow       *syscall.Proc
	procShowWindow       *syscall.Proc
	kernel32             *syscall.DLL
	procGetConsoleWindow *syscall.Proc
)

func init() {
	var err error

	// 加载 user32.dll
	user32, err = syscall.LoadDLL("user32.dll")
	if err != nil {
		fmt.Println("Failed to load user32.dll:", err)
		return
	}

	procFindWindow, err = user32.FindProc("FindWindowW")
	if err != nil {
		fmt.Println("Failed to find FindWindowW:", err)
		return
	}

	procShowWindow, err = user32.FindProc("ShowWindow")
	if err != nil {
		fmt.Println("Failed to find ShowWindow:", err)
		return
	}

	// 加载 kernel32.dll
	kernel32, err = syscall.LoadDLL("kernel32.dll")
	if err != nil {
		fmt.Println("Failed to load kernel32.dll:", err)
		return
	}

	procGetConsoleWindow, err = kernel32.FindProc("GetConsoleWindow")
	if err != nil {
		fmt.Println("Failed to find GetConsoleWindow:", err)
		return
	}

	fmt.Println("Windows API loaded successfully")
}

func findConsoleWindow() uintptr {
	ret, _, _ := procGetConsoleWindow.Call()
	return ret
}

func showWindow(hwnd uintptr, command int) {
	// 调用 ShowWindow API 来显示或隐藏窗口
	// SW_HIDE = 0, SW_SHOW = 5
	procShowWindow.Call(hwnd, uintptr(command))
}

var (
	aria2Cmd        *exec.Cmd
	isWindowVisible bool
	consoleHwnd     uintptr
)

const (
	aria2Path = ".\\aria2c"
	aria2Conf = ".\\aria2.conf"
)

func main() {
	fmt.Println("Program starting...")
	defer func() {
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
	}()

	systray.Run(onReady, onExit)
}

func onReady() {
	fmt.Println("onReady function called")

	consoleHwnd = findConsoleWindow()
	if consoleHwnd == 0 {
		fmt.Println("Can't find console window")
	} else {
		fmt.Println("Console window found:", consoleHwnd)
	}

	// 尝试读取图标
	iconData, err := os.ReadFile(".\\icon.ico")
	if err != nil {
		fmt.Println("Warning: Could not load icon file:", err)
	} else {
		systray.SetIcon(iconData)
		fmt.Println("Icon loaded successfully")
	}

	systray.SetTitle("Aria2 Launcher")
	systray.SetTooltip("Aria2 Running...")

	mToggle := systray.AddMenuItem("Show/Hide", "Show/Hide Aria2 output window")
	mRestart := systray.AddMenuItem("Restart", "Restart Aria2")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the whole app")

	isWindowVisible = false
	showWindow(consoleHwnd, 0)
	go startAria2()

	fmt.Println("Starting event loop...")
	go func() {
		for {
			select {
			case <-mToggle.ClickedCh:
				fmt.Println("Toggle clicked")
				isWindowVisible = !isWindowVisible
				if isWindowVisible {
					showWindow(consoleHwnd, 5)
					mToggle.SetTitle("Hide")
				} else {
					showWindow(consoleHwnd, 0)
					mToggle.SetTitle("Show")
				}
			case <-mRestart.ClickedCh:
				fmt.Println("Restart clicked")
				fmt.Println("Restarting...")
				stopAria2()
				startAria2()
				if !isWindowVisible {
					isWindowVisible = true
					showWindow(consoleHwnd, 5)
					mToggle.SetTitle("Hide")
				}
			case <-mQuit.ClickedCh:
				fmt.Println("Quit clicked")
				systray.Quit()
				return
			}
		}
	}()

	fmt.Println("onReady function completed")
}

func onExit() {
	fmt.Println("Aria2 Launcher exited")
	stopAria2()
}

func startAria2() {
	fmt.Println("Starting Aria2...")
	aria2Cmd = exec.Command(aria2Path, "--conf-path="+aria2Conf, "--enable-rpc=true")
	aria2Cmd.Stdout = os.Stdout
	aria2Cmd.Stderr = os.Stderr
	err := aria2Cmd.Start()

	if err != nil {
		fmt.Println("Failed to start Aria2:", err)
		return
	}

	fmt.Println("Aria2 started, Process ID:", aria2Cmd.Process.Pid)
}

func stopAria2() {
	if aria2Cmd != nil && aria2Cmd.Process != nil {
		fmt.Println("Stopping Aria2(Process ID: %d)", aria2Cmd.Process.Pid)
		if err := aria2Cmd.Process.Kill(); err != nil {
			fmt.Println("Failed to stop Aria2:", err)
		} else {
			fmt.Println("Aria2 stopped")
		}

		aria2Cmd = nil
	}
}
