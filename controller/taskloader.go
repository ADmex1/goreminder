package controller

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/ADmex1/goreminder.git/model"
	"github.com/gen2brain/beeep"
)

func isToday(task model.Task) bool {
	if len(task.Day) == 0 {
		return true
	}
	today := time.Now().Weekday().String()[:3] // using first 3 word (mon, tue, wed,thu)
	for _, d := range task.Day {
		if d == today {
			return true
		}
	}
	return false
}
func DailyTaskHandler(task model.Task) {
	if isToday(task) {
		beeep.Notify("Today's Plan: ", task.Title, "")
		fmt.Printf("Today's Plan: %s\n", task.Title)
	}
}

func TimeBasedHandler(task model.Task) {
	now := time.Now()
	if isToday(task) &&
		now.Hour() == task.Hour &&
		now.Minute() == task.Minute {
		beeep.Notify("Reminder: ", task.Title, "")
		fmt.Printf("%s at %s(%s)\n", task.Title, now.Format("15:05"), now.Weekday())
	}
}

func TaskLoader(filename string) ([]model.Task, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var tasks []model.Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func Dispatch(task model.Task) {
	switch task.Type {
	case "daily":
		DailyTaskHandler(task)
	case "time":
		TimeBasedHandler(task)
	default:
		fmt.Println("Unknown Task Type: ", task.Type)
	}
}
