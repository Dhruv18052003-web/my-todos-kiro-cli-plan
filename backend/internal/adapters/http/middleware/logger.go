package middleware

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type RotatingLogger struct {
	dir         string
	prefix      string
	maxLines    int
	currentFile *os.File
	currentDate string
	lineCount   int
	mu          sync.Mutex
}

func NewRotatingLogger(dir, prefix string, maxLines int) (*RotatingLogger, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	logger := &RotatingLogger{
		dir:      dir,
		prefix:   prefix,
		maxLines: maxLines,
	}

	if err := logger.rotate(); err != nil {
		return nil, err
	}

	return logger, nil
}

func (l *RotatingLogger) Log(message string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	if today != l.currentDate || l.lineCount >= l.maxLines {
		if err := l.rotate(); err != nil {
			return err
		}
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] %s\n", timestamp, message)

	if _, err := l.currentFile.WriteString(line); err != nil {
		return err
	}

	l.lineCount++
	return nil
}

func (l *RotatingLogger) rotate() error {
	if l.currentFile != nil {
		_ = l.currentFile.Close()
	}

	now := time.Now()
	l.currentDate = now.Format("2006-01-02")

	// Find next available file number for today
	fileNum := 1
	for {
		filename := fmt.Sprintf("%s_%s_%03d.log", l.prefix, l.currentDate, fileNum)
		filepath := filepath.Join(l.dir, filename)

		// Check if file exists and count lines
		if _, err := os.Stat(filepath); os.IsNotExist(err) {
			// File doesn't exist, create it
			file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
			if err != nil {
				return err
			}
			l.currentFile = file
			l.lineCount = 0
			return nil
		}

		// File exists, count lines
		file, err := os.Open(filepath)
		if err != nil {
			return err
		}

		scanner := bufio.NewScanner(file)
		lines := 0
		for scanner.Scan() {
			lines++
		}
		_ = file.Close()

		if lines < l.maxLines {
			// File has space, use it
			file, err := os.OpenFile(filepath, os.O_WRONLY|os.O_APPEND, 0644)
			if err != nil {
				return err
			}
			l.currentFile = file
			l.lineCount = lines
			return nil
		}

		// File is full, try next number
		fileNum++
	}
}

func (l *RotatingLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.currentFile != nil {
		return l.currentFile.Close()
	}
	return nil
}
