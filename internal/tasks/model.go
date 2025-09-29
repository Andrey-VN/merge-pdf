package tasks

import (
	"gorm.io/gorm"
)

type Task struct {
	*gorm.Model
	Title  string `json:"title"`
	Status string `json:"status"`
}

func NewTask(title, status string) *Task {
	return &Task{
		Title:  title,
		Status: status,
	}
}

// var letterRunes = []rune("qwertyuiopasdfghjklzxcvbnm")

// func RandStringRunes(n int) string {
// 	b := make([]rune, n)
// 	for i := range letterRunes {
// 		b[i] = letterRunes[rand.Intn(len(letterRunes))]
// 	}
// 	return string(b)
// }
