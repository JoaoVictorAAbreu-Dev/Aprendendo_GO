package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

type Workflow struct {
	Tasks []Task `json:"tasks"`
}

type Task struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Depends []string `json:"depends"`
	Steps   int      `json:"steps"`
}

type TaskReport struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	DurationMS int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

type RunReport struct {
	Completed []TaskReport `json:"completed"`
	Failed    []TaskReport `json:"failed"`
}

func main() {
	var path string
	var workers int

	flag.StringVar(&path, "file", "", "workflow json file")
	flag.IntVar(&workers, "workers", 2, "worker count")
	flag.Parse()

	if path == "" {
		exitErr(errors.New("uso: go run . -file workflow.json [-workers 2]"))
	}
	if workers < 1 {
		exitErr(errors.New("workers deve ser >= 1"))
	}

	workflow, err := loadWorkflow(path)
	if err != nil {
		exitErr(err)
	}
	if err := validateWorkflow(workflow); err != nil {
		exitErr(err)
	}

	report, err := execute(workflow, workers)
	if err != nil {
		exitErr(err)
	}

	printReport(report)
}

func loadWorkflow(path string) (Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Workflow{}, err
	}

	var workflow Workflow
	if err := json.Unmarshal(data, &workflow); err != nil {
		return Workflow{}, err
	}

	return workflow, nil
}

func validateWorkflow(workflow Workflow) error {
	if len(workflow.Tasks) == 0 {
		return errors.New("workflow vazio")
	}

	ids := make(map[string]struct{}, len(workflow.Tasks))
	for _, task := range workflow.Tasks {
		if task.ID == "" {
			return errors.New("task sem id")
		}
		if task.Steps < 1 {
			return fmt.Errorf("task %s precisa ter steps >= 1", task.ID)
		}
		if _, exists := ids[task.ID]; exists {
			return fmt.Errorf("id duplicado: %s", task.ID)
		}
		ids[task.ID] = struct{}{}
	}

	for _, task := range workflow.Tasks {
		for _, dep := range task.Depends {
			if _, ok := ids[dep]; !ok {
				return fmt.Errorf("task %s depende de %s inexistente", task.ID, dep)
			}
		}
	}

	indegree := make(map[string]int, len(workflow.Tasks))
	graph := make(map[string][]string, len(workflow.Tasks))
	for _, task := range workflow.Tasks {
		indegree[task.ID] = len(task.Depends)
		for _, dep := range task.Depends {
			graph[dep] = append(graph[dep], task.ID)
		}
	}

	queue := make([]string, 0, len(workflow.Tasks))
	for id, degree := range indegree {
		if degree == 0 {
			queue = append(queue, id)
		}
	}

	visited := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		visited++
		for _, next := range graph[current] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if visited != len(workflow.Tasks) {
		return errors.New("workflow possui ciclo nas dependencias")
	}

	return nil
}

func execute(workflow Workflow, workers int) (RunReport, error) {
	byID := make(map[string]Task, len(workflow.Tasks))
	dependents := make(map[string][]string, len(workflow.Tasks))
	remaining := make(map[string]int, len(workflow.Tasks))

	for _, task := range workflow.Tasks {
		byID[task.ID] = task
		remaining[task.ID] = len(task.Depends)
		for _, dep := range task.Depends {
			dependents[dep] = append(dependents[dep], task.ID)
		}
	}

	ready := make([]string, 0, len(workflow.Tasks))
	for id, count := range remaining {
		if count == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)

	jobCh := make(chan Task)
	doneCh := make(chan TaskReport)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range jobCh {
				doneCh <- runTask(task)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(doneCh)
	}()

	total := len(workflow.Tasks)
	report := RunReport{
		Completed: make([]TaskReport, 0, total),
		Failed:    make([]TaskReport, 0),
	}

	go func() {
		for _, id := range ready {
			jobCh <- byID[id]
		}
	}()

	completed := 0

	for completed < total {
		taskReport, ok := <-doneCh
		if !ok {
			break
		}
		completed++

		if taskReport.Status == "failed" {
			report.Failed = append(report.Failed, taskReport)
			continue
		}

		report.Completed = append(report.Completed, taskReport)
		for _, next := range dependents[taskReport.ID] {
			remaining[next]--
			if remaining[next] == 0 {
				jobCh <- byID[next]
			}
		}
	}

	close(jobCh)

	sort.Slice(report.Completed, func(i, j int) bool { return report.Completed[i].ID < report.Completed[j].ID })
	sort.Slice(report.Failed, func(i, j int) bool { return report.Failed[i].ID < report.Failed[j].ID })
	return report, nil
}

func runTask(task Task) TaskReport {
	start := time.Now()
	time.Sleep(time.Duration(task.Steps) * 120 * time.Millisecond)

	if task.Steps >= 5 && task.ID == "critical" {
		return TaskReport{
			ID:         task.ID,
			Name:       task.Name,
			Status:     "failed",
			DurationMS: time.Since(start).Milliseconds(),
			Error:      "critical task exceeded safe step threshold",
		}
	}

	return TaskReport{
		ID:         task.ID,
		Name:       task.Name,
		Status:     "ok",
		DurationMS: time.Since(start).Milliseconds(),
	}
}

func printReport(report RunReport) {
	pretty, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(pretty))
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
