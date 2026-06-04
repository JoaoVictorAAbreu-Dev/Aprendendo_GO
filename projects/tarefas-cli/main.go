package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	store, err := loadTasks(defaultStorePath())
	if err != nil {
		exitErr(err)
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			exitErr(errors.New("uso: add <titulo>"))
		}
		title := strings.TrimSpace(strings.Join(os.Args[2:], " "))
		if title == "" {
			exitErr(errors.New("titulo vazio"))
		}
		store.Add(title)
	case "list":
		store.List()
		return
	case "done":
		if len(os.Args) != 3 {
			exitErr(errors.New("uso: done <id>"))
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			exitErr(errors.New("id invalido"))
		}
		if err := store.MarkDone(id); err != nil {
			exitErr(err)
		}
	case "delete":
		if len(os.Args) != 3 {
			exitErr(errors.New("uso: delete <id>"))
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			exitErr(errors.New("id invalido"))
		}
		if err := store.Delete(id); err != nil {
			exitErr(err)
		}
	default:
		printUsage()
		os.Exit(1)
	}

	if err := saveTasks(defaultStorePath(), store.Tasks); err != nil {
		exitErr(err)
	}

	fmt.Println("ok")
}

func printUsage() {
	fmt.Println("uso:")
	fmt.Println("  add <titulo>")
	fmt.Println("  list")
	fmt.Println("  done <id>")
	fmt.Println("  delete <id>")
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func defaultStorePath() string {
	return filepath.Join(".", ".data", "tarefas.json")
}

type TaskStore struct {
	Tasks []Task
}

func (s *TaskStore) Add(title string) {
	nextID := 1
	for _, task := range s.Tasks {
		if task.ID >= nextID {
			nextID = task.ID + 1
		}
	}

	s.Tasks = append(s.Tasks, Task{
		ID:        nextID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now().UTC(),
	})
}

func (s *TaskStore) MarkDone(id int) error {
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			s.Tasks[i].Done = true
			return nil
		}
	}

	return fmt.Errorf("tarefa %d nao encontrada", id)
}

func (s *TaskStore) Delete(id int) error {
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("tarefa %d nao encontrada", id)
}

func (s *TaskStore) List() {
	if len(s.Tasks) == 0 {
		fmt.Println("nenhuma tarefa cadastrada")
		return
	}

	for _, task := range s.Tasks {
		status := "[ ]"
		if task.Done {
			status = "[x]"
		}
		fmt.Printf("%s %d - %s\n", status, task.ID, task.Title)
	}
}

func loadTasks(path string) (*TaskStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &TaskStore{Tasks: []Task{}}, nil
		}
		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return &TaskStore{Tasks: tasks}, nil
}

func saveTasks(path string, tasks []Task) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

