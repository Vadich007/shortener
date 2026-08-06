package flags

import "flag"

type Flags struct {
	A         string
	G         string
	B         string
	F         string
	D         string
	S         string
	E         bool
	T         string
	AuditFile string
	AuditURL  string
	Config    string
}

// ParseFlags разбирает флаги командной строки и дополнительно возвращает
// множество имён флагов, заданных пользователем явно. Это нужно, чтобы отличить
// флаг со значением по умолчанию от значения, которое должно быть переопределено
// более низкоприоритетным источником конфигурации (файлом конфигурации).
func ParseFlags() (Flags, map[string]bool) {
	f := Flags{}
	flag.StringVar(&f.A, "a", "localhost:8080", "HTTP server address")
	flag.StringVar(&f.G, "g", "localhost:3200", "gRPC server address")
	flag.StringVar(&f.B, "b", "http://localhost:8080", "base address")
	flag.StringVar(&f.F, "f", "storage/storage.json", "file storage path")
	flag.StringVar(&f.D, "d", "", "database address")
	flag.StringVar(&f.S, "s", "secretkey", "JWT secret key")
	flag.BoolVar(&f.E, "e", false, "enable HTTPS")
	flag.StringVar(&f.T, "t", "", "trusted subnet in CIDR notation")
	flag.StringVar(&f.AuditFile, "audit-file", "", "audit log file path")
	flag.StringVar(&f.AuditURL, "audit-url", "", "audit remote server URL")
	flag.StringVar(&f.Config, "c", "", "config file path")
	flag.StringVar(&f.Config, "config", "", "config file path")
	flag.Parse()

	set := make(map[string]bool)
	flag.Visit(func(fl *flag.Flag) {
		set[fl.Name] = true
	})

	return f, set
}
