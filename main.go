package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: go run main.go <task1|task2>")
		fmt.Println("可用的作业:")
		fmt.Println("  task1 - 第一个作业")
		fmt.Println("  task2 - 第二个作业")
		return
	}

	taskName := os.Args[1]

	switch taskName {
	case "task1":
		runTask("task1")
	case "task2":
		runTask("task2")
	default:
		fmt.Printf("未知的作业: %s\n", taskName)
		fmt.Println("可用的作业: task1, task2")
	}
}

func runTask(taskName string) {
	fmt.Printf("运行 %s...\n", taskName)
	fmt.Println("==================")

	cmd := exec.Command("go", "run", taskName+"/main.go")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Printf("运行 %s 时出错: %v\n", taskName, err)
	}
}
