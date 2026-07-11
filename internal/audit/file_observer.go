package audit

import (
	"encoding/json"
	"os"
)

// FileObserver записывает аудит-события в файл в формате newline-delimited JSON.
type FileObserver struct {
	file *os.File
}

// NewFileObserver открывает файл по указанному пути и возвращает FileObserver.
// Файл остаётся открытым до вызова Close.
func NewFileObserver(path string) (*FileObserver, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &FileObserver{file: file}, nil
}

// Notify сериализует событие в JSON и дописывает его в открытый файл.
func (f *FileObserver) Notify(e Event) {
	data, err := json.Marshal(e)
	if err != nil {
		return
	}
	data = append(data, '\n')
	f.file.Write(data)
}

// Close закрывает файловый дескриптор.
func (f *FileObserver) Close() error {
	return f.file.Close()
}
