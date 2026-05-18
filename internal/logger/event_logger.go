package logger

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"
)

var EventLoggers = NewEventLogger("log.txt")

type EventLogger struct {
	filePath       string
	eventsChan     chan string
	completionChan chan string
	wg             sync.WaitGroup
	stopChan       chan struct{}
}

func NewEventLogger(filePath string) *EventLogger {
	return &EventLogger{
		filePath:       filePath,
		eventsChan:     make(chan string, 100),
		completionChan: make(chan string, 100),
		stopChan:       make(chan struct{}),
	}
}

func (el *EventLogger) LogEvent(event string) {
	select {
	case el.eventsChan <- event:
		fmt.Printf("Event %s send in channel.\n", event)
	case <-el.stopChan:
		fmt.Printf("Event %s has been closed.\n", event)
		return
	default:
		log.Printf("[WARNING]: Event channel is full, event dropped: %s at %v", event, time.Now())
	}
}

func (el *EventLogger) Start() {
	el.wg.Add(1)
	go el.worker()
}

func (el *EventLogger) worker() {

	defer el.wg.Done()

	file, err := os.OpenFile(el.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("[WARNING]: Error opening file: %v", err)
		return
	}
	defer file.Close()

	for {
		select {
		case event := <-el.eventsChan:

			delay := time.Duration(rand.Intn(1000)+1000) * time.Millisecond
			time.Sleep(delay)

			timestamp := time.Now().Format("2006-01-02 15:04:05")
			logLine := fmt.Sprintf("[%s] %s\n", timestamp, event)

			if _, err := file.WriteString(logLine); err != nil {
				log.Printf("[WARNING]: Error writing to file: %v", err)
			} else {
				fmt.Printf("[INFO]: Event logged successfully wrote to log: %s\n", logLine)
				select {
				case el.completionChan <- event:
				default:
				}
			}

		case <-el.stopChan:
			fmt.Println("[INFO]: Worker received stop signal, processing remaining events...")

			for len(el.eventsChan) > 0 {
				event := <-el.eventsChan
				timestamp := time.Now().Format("2006-01-02 15:04:05")
				logLine := fmt.Sprintf("[%s] %s\n", timestamp, event)
				if _, err := file.WriteString(logLine); err != nil {
					log.Printf("[WARNING]: Error writing to file: %v", err)
				} else {
					fmt.Printf("[INFO]: Wrote remaining event: %s\n", logLine)
				}
			}
			fmt.Println("[INFO]: Worker stopped")
			return
		}
	}
}

func (el *EventLogger) Stop() {
	close(el.stopChan)
	el.wg.Wait()
	close(el.eventsChan)
	close(el.completionChan)
	log.Println("[INFO]: Event channel closed")
}
