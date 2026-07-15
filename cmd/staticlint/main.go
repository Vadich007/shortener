// Command staticlint — собственный multichecker статического анализа кода
// проекта shortener.
//
// # Запуск
//
// Соберите бинарник и запустите его так же, как обычный go vet — передав
// путь до пакетов, которые нужно проверить:
//
//	go build -o staticlint ./cmd/staticlint
//	./staticlint ./...
//
// Либо без предварительной сборки:
//
//	go run ./cmd/staticlint ./...
//
// Multichecker завершится с ненулевым кодом возврата и выведет список
// найденных замечаний в формате "файл:строка:колонка: сообщение (имя
// анализатора)", если хотя бы один из анализаторов обнаружит проблему.
// Отдельные анализаторы можно включать/выключать флагами вида
// -<имя_анализатора>=false, полный список флагов — по -help.
//
// # Состав multichecker
//
// В набор включены четыре группы анализаторов:
//
//  1. Стандартные анализаторы пакета golang.org/x/tools/go/analysis/passes —
//     находят типичные ошибки и подозрительные конструкции в коде на этапе
//     компиляции/сборки (в духе go vet). Назначение каждого анализатора этой
//     группы описано рядом с его добавлением в срез checks ниже.
//
//  2. Все анализаторы класса SA пакета staticcheck.io (honnef.co/go/tools/staticcheck) —
//     находят вероятные баги и проблемы производительности: некорректное
//     использование стандартной библиотеки, забытые проверки ошибок,
//     бесполезные или заведомо неверные конструкции и т.п.
//
//  3. Все анализаторы класса S пакета staticcheck.io (honnef.co/go/tools/simple) —
//     предлагают упрощения кода, не меняющие его поведение (например, замену
//     громоздких конструкций на более идиоматичные). Этим выполняется
//     требование включить не менее одного анализатора класса, отличного от SA.
//
//  4. Два публичных анализатора сторонних авторов:
//     - github.com/timakin/bodyclose/passes/bodyclose — находит HTTP-ответы
//     (http.Response), у которых не вызывается Body.Close(), что приводит к
//     утечке соединений;
//     - github.com/gostaticanalysis/nilerr — находит места, где ошибка
//     проверена (err != nil), но по ошибке функция возвращает nil вместо
//     самой err, из-за чего вызывающий код не узнаёт о произошедшей ошибке.
//
// Дополнительно подключён собственный анализатор noosexit (пакет
// cmd/staticlint/noosexit), запрещающий прямой вызов os.Exit в функции main
// пакета main — подробности в документации пакета noosexit.
package main

import (
	"github.com/Vadich007/shortener/cmd/staticlint/noosexit"
	"github.com/gostaticanalysis/nilerr"
	"github.com/timakin/bodyclose/passes/bodyclose"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"
	"golang.org/x/tools/go/analysis/passes/appends"
	"golang.org/x/tools/go/analysis/passes/asmdecl"
	"golang.org/x/tools/go/analysis/passes/assign"
	"golang.org/x/tools/go/analysis/passes/atomic"
	"golang.org/x/tools/go/analysis/passes/atomicalign"
	"golang.org/x/tools/go/analysis/passes/bools"
	"golang.org/x/tools/go/analysis/passes/buildtag"
	"golang.org/x/tools/go/analysis/passes/cgocall"
	"golang.org/x/tools/go/analysis/passes/composite"
	"golang.org/x/tools/go/analysis/passes/copylock"
	"golang.org/x/tools/go/analysis/passes/deepequalerrors"
	"golang.org/x/tools/go/analysis/passes/errorsas"
	"golang.org/x/tools/go/analysis/passes/httpresponse"
	"golang.org/x/tools/go/analysis/passes/ifaceassert"
	"golang.org/x/tools/go/analysis/passes/loopclosure"
	"golang.org/x/tools/go/analysis/passes/lostcancel"
	"golang.org/x/tools/go/analysis/passes/nilfunc"
	"golang.org/x/tools/go/analysis/passes/nilness"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/analysis/passes/shadow"
	"golang.org/x/tools/go/analysis/passes/shift"
	"golang.org/x/tools/go/analysis/passes/sigchanyzer"
	"golang.org/x/tools/go/analysis/passes/sortslice"
	"golang.org/x/tools/go/analysis/passes/stdmethods"
	"golang.org/x/tools/go/analysis/passes/stringintconv"
	"golang.org/x/tools/go/analysis/passes/structtag"
	"golang.org/x/tools/go/analysis/passes/testinggoroutine"
	"golang.org/x/tools/go/analysis/passes/tests"
	"golang.org/x/tools/go/analysis/passes/timeformat"
	"golang.org/x/tools/go/analysis/passes/unmarshal"
	"golang.org/x/tools/go/analysis/passes/unreachable"
	"golang.org/x/tools/go/analysis/passes/unsafeptr"
	"golang.org/x/tools/go/analysis/passes/unusedresult"
	"golang.org/x/tools/go/analysis/passes/unusedwrite"
	"honnef.co/go/tools/simple"
	"honnef.co/go/tools/staticcheck"
)

func main() {
	var checks []*analysis.Analyzer

	// Стандартные анализаторы golang.org/x/tools/go/analysis/passes.
	checks = append(checks,
		appends.Analyzer,
		asmdecl.Analyzer,
		assign.Analyzer,
		atomic.Analyzer,
		atomicalign.Analyzer,
		bools.Analyzer,
		buildtag.Analyzer,
		cgocall.Analyzer,
		composite.Analyzer,
		copylock.Analyzer,
		deepequalerrors.Analyzer,
		errorsas.Analyzer,
		httpresponse.Analyzer,
		ifaceassert.Analyzer,
		loopclosure.Analyzer,
		lostcancel.Analyzer,
		nilfunc.Analyzer,
		nilness.Analyzer,
		printf.Analyzer,
		shadow.Analyzer,
		shift.Analyzer,
		sigchanyzer.Analyzer,
		sortslice.Analyzer,
		stdmethods.Analyzer,
		stringintconv.Analyzer,
		structtag.Analyzer,
		testinggoroutine.Analyzer,
		tests.Analyzer,
		timeformat.Analyzer,
		unmarshal.Analyzer,
		unreachable.Analyzer,
		unsafeptr.Analyzer,
		unusedresult.Analyzer,
		unusedwrite.Analyzer,
	)

	// Анализаторы класса SA (staticcheck)
	for _, a := range staticcheck.Analyzers {
		checks = append(checks, a.Analyzer)
	}

	// Анализаторы класса S (simple)
	for _, a := range simple.Analyzers {
		checks = append(checks, a.Analyzer)
	}

	// Публичные анализаторы сторонних авторов.
	checks = append(checks,
		bodyclose.Analyzer, // незакрытое тело HTTP-ответа
		nilerr.Analyzer,    // возврат nil вместо проверенной ошибки err
	)

	// Собственный анализатор: запрет прямого os.Exit в main пакета main.
	checks = append(checks, noosexit.Analyzer)

	multichecker.Main(checks...)
}
