<div align="center">

<img src="build/appicon.png" alt="Zapret Island" width="84" height="84" />

# Zapret Island

**Минималистичный desktop-виджет для Windows 10/11 в стиле Dynamic Island / Dark Glass**  
для управления обходом DPI (`winws.exe` / `winws2.exe`), автоподбора `.bat`-стратегий, мониторинга сети и стресс-теста серверов Valorant.

[![Platform](https://img.shields.io/badge/Platform-Windows%2010%2F11%20x64-0078D6?style=for-the-badge&logo=windows&logoColor=white)](https://github.com/SSSmilar/Zapret-Island)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000?style=for-the-badge)](https://wails.io/)
[![React](https://img.shields.io/badge/React%2018-TypeScript-61DAFB?style=for-the-badge&logo=react&logoColor=black)](https://react.dev/)
[![Tests](https://img.shields.io/badge/Tests-Passing-22C55E?style=for-the-badge&logo=checkmarx&logoColor=white)](#-тесты-и-проверки-качества)
[![Portable](https://img.shields.io/badge/Portable-config.json-8B5CF6?style=for-the-badge)](https://github.com/SSSmilar/Zapret-Island/releases)

</div>

---

## Возможности

### Dynamic Island и Zero-Interference
- **Два режима отображения:** компактная свёрнутая **пилюля** (`312×56`) со статусом и быстрым тумблером Вкл/Выкл и развёрнутая **карточка** (`420×540`) с 4 вертикальными экранами.
- **Только рабочий стол (0% нагрузки в играх):** виджет автоматически скрывается при переключении на любое приложение или полноэкранную игру (`SHQueryUserNotificationState`), ставя на паузу опрос трафика и анимации. Сам `winws.exe` продолжает работать в фоне.
- **Удобная навигация:** переключение вкладок кликом по точкам справа или колесом мыши строго по правой панели-индикатору (со сглаженной зоной наведения и защитой от двойного скролла), не мешая прокрутке списков внутри вкладок.
- **Системный трей:** индикатор статуса (зелёный / жёлтый / красный) и быстрое меню переключения стратегий.

### Универсальный парсер `.bat` и надёжный запуск
- Автоматически сканирует выбранную папку Zapret (`fsnotify` + кнопка «Обновить») и находит все рабочие `.bat`-стратегии с `winws.exe` / `winws2.exe` (игнорируя `service.bat`, `check_updates.bat` и служебные скрипты).
- Разрешает переменные (`set BIN=...`, `set LISTS=...`, `%~dp0`, `%GameFilter%`) и многострочные переносы `^`.
- **Никаких окон `cmd.exe` и зомби-процессов:** прямой запуск с `CREATE_NO_WINDOW` и привязкой к **Windows Job Object** (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`). При выходе, смене стратегии или краше ядро Windows гарантированно завершает дочерний `winws`.
- **Быстрые твики в один клик:** тумблеры **«Фикс Spotify»** (домены и CDN обложек) и **«Game Filter»** (`1024-65535` / `12`), плюс **Автозапуск с Windows** через Планировщик заданий (`Выкл` / `Последняя` / `Авто + лучшая`).

### Честные проверки сети и стресс-тест Valorant
- **17+ параллельных проверок сервисов:** TLS 1.3 + HTTP HEAD (YouTube, Discord Web, Riot Auth, Spotify Web/CDN, GitHub, Twitch, Steam, Roblox и др.), реальный **UDP STUN** для Discord Voice, пользовательские домены и общий пинг до `1.1.1.1`.
- **Автопрогон стратегий:** последовательно тестирует все `.bat`, сохраняет историю и таймстампы в `results.json`, подсвечивает лучшую стратегию и возвращает исходную.
- **Монитор трафика `NET UP / NET DOWN`:** реальная скорость в Mbps через Win32 `GetIfTable2` (работает только пока виджет видим).
- **Игровые серверы Valorant EU (3 узла, чистый ICMP):**
  - **Stockholm (SE):** `185.76.9.135`
  - **Frankfurt (DE):** `185.102.219.93`
  - **Warsaw (PL):** `185.246.208.67`
- **Стресс-тест Valorant (`60с` / `90с`):**
  - Нативный потоковый Win32 `IcmpSendEcho` (без спавна `ping.exe`) каждые `250 мс` (240–360 пакетов на каждый сервер параллельно).
  - Живые обновления раз в `500 мс`: `Avg / Max` мс, `Loss %` (точность `0.1%`), `Jitter`, счётчик спайков (`> Avg + 20 мс` или `> 120 мс`), бейдж активной стратегии (или `Zapret ВЫКЛ`) для сравнения до/после.
  - Компактный **SVG sparkline** последних 60 пакетов с красными рисками потерь и жёлтыми точками на спайках + итоговый вердикт (**Чисто** / **Спайки** / **Потери**).

### Тема и Dark Glass
- Синхронизация акцента с текущими обоями рабочего стола (`SPI_GETDESKWALLPAPER`) или системным акцентом Windows DWM, либо ручной выбор из 8 пресетов / HEX-палитры.
- Настройка прозрачности, оттенка (tint), размытия обоев, скорости анимаций (`0x` – `1.5x`) и скрытия из панели задач.

---

## Тесты и проверки качества

Все ключевые подсистемы покрыты автоматическими unit-тестами Go и строгой проверкой типов TypeScript + production-сборкой Wails:

| Модуль / Слой | Что проверяется | Тесты | Статус |
| :--- | :--- | :--- | :---: |
| **`internal/runner`** | Парсинг `.bat` (Flowseal, `winws2.exe` + Lua, пробелы в путях, переносы `^`), фильтрация служебных скриптов, Spotify Fix, Game Filter | `10 / 10` | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |
| **`internal/netcheck`** | Автопрогон стратегий и откат, TLS/HTTP RTT, UDP STUN, статистика пинга/джиттера, `results.json` история, **стресс-тест Valorant** (вердикты, спайки, 60-пакетное окно, JSON `servers: []`), `GetIfTable2` | `12 / 12`* | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |
| **`internal/config`** | Дефолтные 3 сервера Valorant (`SE / DE / PL`), мягкая автомиграция legacy `config.json` (London, Paris, AWS, `onet.pl`, Riot Direct) с сохранением на диск | `3 / 3` | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |
| **`internal/theme`** | Извлечение доминирующего цвета из обоев, фильтрация серого, HEX/RGB/ABGR конвертация, генерация превью обоев | `5 / 5`* | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |
| **`internal/autostart`** | Генерация XML-задачи Планировщика заданий Windows (`--autostart`, повышенные права) | `1 / 1` | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |
| **Frontend (`tsc + vite`)** | Строгая проверка типов TypeScript, сборка бандла React + Tailwind + Framer Motion | `0 errors` | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |
| **Release (`wails build`)** | Сборка единого портативного бинарника `build/bin/zapret-island.exe` (`windows/amd64`) | `OK` | ![PASS](https://img.shields.io/badge/PASS-22C55E?style=flat-square) |

<sub>* Интеграционные smoke-тесты с нативным `IcmpCreateFile` (`TestPingSeries_LoopbackICMP`, `TestStressTester_LoopbackAndStop`) требуют запуска от имени администратора и автоматически пропускаются (`SKIP`) в не-elevated окружении.</sub>

---

## Быстрый старт (Portable)

1. Скачайте `zapret-island.exe` со страницы [Releases](https://github.com/SSSmilar/Zapret-Island/releases).
2. Поместите `zapret-island.exe` рядом с вашей папкой Zapret (или выберите путь к папке с `.bat` на вкладке **«Стратегии»**).
3. Запустите приложение (требуются права администратора для работы драйвера `WinDivert` и нативного ICMP).
4. Все настройки и история замеров хранятся портативно рядом с `.exe` в файлах `config.json` и `results.json`.

---

## Сборка из исходников

### Требования
- **Go 1.23+**
- **Node.js 18+** & `npm`
- **Wails CLI v2** (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- **WebView2 Runtime** (встроен в Windows 11)

### Команды

```powershell
# Запуск всех Go unit-тестов
go test -v -count=1 ./...

# Проверка TypeScript и сборка фронтенда
npm --prefix frontend run build

# Сборка релизного бинарника -> build/bin/zapret-island.exe
wails build
```

---

## Структура проекта

```text
├── main.go                     # Точка входа Wails v2 и настройки безрамочного окна
├── app.go                      # Wails-биндинги и связка всех сервисов
├── internal/
│   ├── autostart/              # Автозапуск через Планировщик заданий Windows
│   ├── config/                 # Портативный config.json + мягкая автомиграция
│   ├── desktopwatch/           # Zero-interference детектор рабочего стола, форма окна, трей
│   ├── netcheck/               # HTTP/TLS, UDP STUN, ICMP ping, Benchmark, StressTester, GetIfTable2
│   ├── runner/                 # Парсер .bat, Windows Job Object, WinDivert, Spotify Fix, Game Filter
│   └── theme/                  # Обои рабочего стола, доминирующий цвет, DWM акцент
└── frontend/src/
    ├── App.tsx                 # Состояние виджета, события Wails, навигация
    ├── components/             # GlassBackdrop, PillView, VerticalNavDots
    ├── screens/                # ControlScreen, StrategiesScreen, NetworkScreen, ThemeScreen
    ├── lib/                    # Типизированные обёртки Wails API и форматирование
    └── types/                  # TypeScript-контракты API
```
