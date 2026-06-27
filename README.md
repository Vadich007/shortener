# go-musthave-shortener-tpl

Шаблон репозитория для трека «Сервис сокращения URL».

## Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без префикса `https://`) для создания модуля.

## Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m v2 template https://github.com/Yandex-Practicum/go-musthave-shortener-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/v2 .github
```

Затем добавьте полученные изменения в свой репозиторий.

## Запуск автотестов

Для успешного запуска автотестов называйте ветки `iter<number>`, где `<number>` — порядковый номер инкремента. Например, в ветке с названием `iter4` запустятся автотесты для инкрементов с первого по четвёртый.

При мёрже ветки с инкрементом в основную ветку `main` будут запускаться все автотесты.

Подробнее про локальный и автоматический запуск читайте в [README автотестов](https://github.com/Yandex-Practicum/go-autotests).

## Профилирование памяти

### Результат сравнения профилей

```
pprof -top -diff_base=profiles/base.pprof profiles/result.pprof
```

```
File: service.test.exe
Type: alloc_space
Time: 2026-06-27 11:44:19 MSK
Showing nodes accounting for -273.18MB, 10.19% of 2680.91MB total
Dropped 30 nodes (cum <= 13.40MB)
      flat  flat%   sum%        cum   cum%
 -418.18MB 15.60% 15.60%  -418.18MB 15.60%  github.com/Vadich007/shortener/internal/repository/memory.(*MemoryLinkRepository).GetUserUrls
  254.02MB  9.47%  6.12%  -164.16MB  6.12%  github.com/Vadich007/shortener/internal/service.(*LinkService).GetUserUrls
 -124.50MB  4.64% 10.77%  -124.50MB  4.64%  encoding/hex.EncodeToString (inline)
      98MB  3.66%  7.11%   -26.50MB  0.99%  github.com/Vadich007/shortener/pkg/shorter.Shorten
  -74.02MB  2.76%  9.87%   -87.52MB  3.26%  github.com/Vadich007/shortener/internal/service.(*LinkService).AddLinksBatch
  -20.50MB  0.76% 10.64%   -17.50MB  0.65%  github.com/Vadich007/shortener/internal/model.NewLinkAlreadyExistError
    8.50MB  0.32% 10.32%      -22MB  0.82%  github.com/Vadich007/shortener/internal/service.(*LinkService).AddLink
       7MB  0.26% 10.06%        3MB  0.11%  fmt.errorf
   -3.50MB  0.13% 10.19%    -3.50MB  0.13%  errors.New (inline)
         0     0% 10.19%        3MB  0.11%  fmt.Errorf (inline)
         0     0% 10.19%   -17.50MB  0.65%  github.com/Vadich007/shortener/internal/repository/memory.(*MemoryLinkRepository).AddLink
         0     0% 10.19%      -11MB  0.41%  github.com/Vadich007/shortener/internal/repository/memory.(*MemoryLinkRepository).AddLinksBatch
         0     0% 10.19%      -22MB  0.82%  github.com/Vadich007/shortener/internal/service.BenchmarkAddLink
         0     0% 10.19%   -87.52MB  3.26%  github.com/Vadich007/shortener/internal/service.BenchmarkAddLinksBatch
         0     0% 10.19%  -164.16MB  6.12%  github.com/Vadich007/shortener/internal/service.BenchmarkGetUserUrls
         0     0% 10.19%  -274.20MB 10.23%  testing.(*B).run1.func1
         0     0% 10.19%  -273.68MB 10.21%  testing.(*B).runN
```

Итоговое снижение потребления памяти: **-273 MB** из 2681 MB суммарных аллокаций (**-10.2%**).

| Бенчмарк | До | После | Экономия |
|---|---|---|---|
| `BenchmarkAddLinksBatch` | 1984 B/op, 35 allocs | 1696 B/op, 33 allocs | -14% памяти |
| `BenchmarkGetUserUrls` | 15680 B/op, 107 allocs | 9856 B/op, 101 allocs | -37% памяти |
| `BenchmarkGetLink` | 0 B/op, 0 allocs | 0 B/op, 0 allocs | — |

## Структура проекта

Приведённая в этом репозитории структура проекта является рекомендуемой, но не обязательной.

Это лишь пример организации кода, который поможет вам в реализации сервиса.

При необходимости можно вносить изменения в структуру проекта, использовать любые библиотеки и предпочитаемые структурные паттерны организации кода приложения, например:
- **DDD** (Domain-Driven Design)
- **Clean Architecture**
- **Hexagonal Architecture**
- **Layered Architecture**
