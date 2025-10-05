package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ADmex1/goreminder.git/controller"
	"github.com/ADmex1/goreminder.git/model"
)

func loadtask(filename string) ([]model.Task, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var tasks []model.Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}
func runScheduler(tasks []model.Task) {
	// Run all "daily" tasks once at startup
	for _, task := range tasks {
		if task.Type == "daily" {
			controller.Dispatch(task)
		}
	}

	// Keep checking for "time" tasks
	for {
		for _, task := range tasks {
			if task.Type == "time" {
				controller.Dispatch(task)
			}
		}
		time.Sleep(time.Second)
	}
}

func main() {
	tasks, err := loadtask("data.json")
	if err != nil {
		fmt.Println("Error loading schedule:", err)
		return
	}

	fmt.Println("Scheduler started")
	time.Sleep(15 * time.Second)
	runScheduler(tasks)
	f, _ := os.OpenFile("scheduler.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	log.SetOutput(f)

}
