package audit

import (
	"encoding/json"
	"os"
)

// FileObserver записывает аудит-события в файл в формате newline-delimited JSON.
type FileObserver struct {
	path string
}

// NewFileObserver создаёт FileObserver, дописывающий события в файл по указанному пути.
func NewFileObserver(path string) *FileObserver {
	return &FileObserver{path: path}
}

// Notify сериализует событие в JSON и дописывает его в файл.
func (f *FileObserver) Notify(e Event) {
	data, err := json.Marshal(e)
	if err != nil {
		return
	}
	data = append(data, '\n')

	file, err := os.OpenFile(f.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	file.Write(data)
}
