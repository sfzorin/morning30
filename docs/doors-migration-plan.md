# План миграции веб-сайта morning30 с `doors` на stateless Go HTTP

Дата составления: 11 декабря 2026  
Статус: **выполнено в ветке `remove-doors`**

---

## 1. Зачем съезжаем с `doors`

Ранее веб-интерфейс использовал `github.com/doors-dev/doors` (`v0.13.9`) и шаблонизатор `github.com/doors-dev/gox`. `doors` хранил живое состояние каждой открытой вкладки в оперативной памяти Go-сервера и поддерживал синхронизацию DOM через длинные HTTP-соединения (`/s/<instanceId>`).

На мобильных сетях, за Cloudflare/ТСПУ и внутри мобильных обёрток (iOS `WKWebView`, Android TWA) эта архитектура создавала системные проблемы:

1. **Чувствительность к сети и блокировкам стримов:** обрыв или задержка фонового канала `/s/...` приводили к `410 Gone` и принудительному `location.reload()` со стороны клиентского рантайма `doors`.
2. **Потеря состояния при деплое и после фона:** любой рестарт контейнера `morning30-web` или простой вкладки дольше TTL стирал in-memory сессии `doors` (из-за чего в `app.gox` приходилось ставить авто-перезагрузку после 15 минут фона).
3. **Задержка гидратации и потеря первого тапа:** обработчики `data-d0c` навешивались только после загрузки клиентского бандла `doors` (приходилось поддерживать костыли `assets/early-controls.js` и `assets/editor-view.js`).
4. **Конфликты роутинга в мобильных WebView/TWA:** `doors` делал `history.pushState` до ответа серверного хука, из-за чего в `assets/app-bridge.js` и `assets/player.js` приходилось обходить его навигацию полными переходами.
5. **Ручная синхронизация авторизации:** в `main.go` приходилось держать `browserSessions sync.Map`, чтобы вручную завершать старые `doors`-сессии при OAuth-логине и апгрейде гостя.

---

## 2. Реализованная архитектура (Stateless Go SSR)

1. **Один компактный Go-бинарник без кодогенерации и без внешних зависимостей:**
   * Типобезопасный HTML-рендерер **`internal/htmlx`**: чистый Go (`Node`, авто-экранирование текста и атрибутов, поддержка SVG и безопасная сериализация JSON в `<script type="application/json" data-m30-json="...">`). Сборка выполняется обычным `go build ./...` без внешних генераторов (`gox` / `templ`).
   * Роутинг: стандартный Go 1.22+ `http.ServeMux` в `segments/pages/server.go` (`pages.NewHandler`).
2. **Частичные обновления UI без перезагрузки страницы (`assets/ui.js`):**
   * Прогрессивное улучшение поверх обычных `<a href>` и `<form method="post">`: даже до загрузки JS любой клик или отправка формы штатно работают по HTTP, а с `assets/ui.js` выполняются мгновенные частичные подмены DOM (`[data-swap]`), автосохранение настроек и профиля (`[data-autosave]`), мгновенный отклик ползунков (`[data-unit-tpl]`, `[data-level-base]`), живой поиск с дебаунсом (`[data-live-search]`) и оптимистичный пузырёк ожидания ответа ИИ-тренера (`[data-coach-ask]`).
3. **Авторизация и защита форм (Stateless):**
   * Сессия читается напрямую из SQLite по `HttpOnly` cookie `session` на каждый запрос (язык для неавторизованных посетителей хранится в cookie `lang` с фоллбэком на `Accept-Language`). В памяти Go-сервера больше нет состояния вкладок.
   * Защита всех мутирующих `POST`-маршрутов от CSRF: стандартный `http.NewCrossOriginProtection()` из `net/http`.
4. **Полная совместимость с клиентскими движками:**
   * `assets/player.js`, `assets/workout-state.js`, `assets/workout-home.js`, `assets/fitness-test.js`, `assets/app-bridge.js` и все их unit-тесты (`node --test assets/*.test.mjs`) сохранены с минимальным inline-шимом `$data(key)` / `$sys.clean(fn)` в `<head>`.
5. **Кэширование статики:**
   * В `assets/embed.go` при старте вычисляются SHA-256 хэши от `style.css` и `ui.js` (`/static/_/main.<hash>.css`, `/static/_/ui.<hash>.js`), которые отдаются с `Cache-Control: public, max-age=31536000, immutable`.

---

## 3. Выполненные этапы

### Фаза 0. Базовый каркас (`internal/htmlx`, `assets/ui.js`, `segments/pages/server.go`)
* [x] Типизированный HTML-билдер `internal/htmlx` с unit-тестами.
* [x] Stateless роутер, чтение сессии из БД/cookie, `http.CrossOriginProtection`, HTML-оболочка PWA/SEO, страница `404 Not Found`.
* [x] Контент-хэшированная раздача `style.css` и `ui.js`.

### Фаза 1. Автономные экраны: Тренировка и Фитнес-тест (`/day/{day}`, `/start`, `/test`, `/fitness`)
* [x] `segments/pages/workout.go` (`GET /start`, `GET /day/{day}`).
* [x] `segments/pages/fitness.go` (`GET /test`, `GET /fitness`, форма профиля и шкалы зон/графики истории).

### Фаза 2. Авторизация, Главная и План на сегодня (`/login`, `/register`, `/`, `/today`)
* [x] `segments/pages/auth.go` (`GET/POST /login`, `GET/POST /register`, `POST /auth/guest`, `POST /auth/lang`, `POST /logout`).
* [x] `segments/pages/home.go` (`GET /` с навигацией по месяцам `?m=` и частичной подменой `.calendar`).
* [x] `segments/pages/today.go` (`GET /today`, `POST /today/remove`, `POST /today/replace`).

### Фаза 3. Программы и Библиотека упражнений (`/programs`, `/library`)
* [x] `segments/pages/exercise_ui.go`, `icons.go`, `logo.go`, `common.go`.
* [x] `segments/pages/programs.go` (`GET /programs`, превью по дням, `POST /programs/select`, `star`, `unselect`, `rename`).
* [x] `segments/pages/library.go` (`GET /library` с живым поиском и фильтрами, карточка техники, `POST /library/add`).

### Фаза 4. Настройки и Редактор 30 дней (`/settings`, `/program`, `/settings/exercises`, `/editor`)
* [x] `segments/pages/settings.go` (`GET /settings`, `GET /program`, `GET /settings/exercises`, скачивание JSON `GET /api/program/workout.json` и `GET /api/exercises/{id}/workout.json`, автосохранение профиля, пауз, кругов, сложности, голоса и имени, сброс прогресса и удаление аккаунта).
* [x] `segments/pages/editor.go` (`GET /editor`, `POST /editor/mutate`, `POST /editor/save` с проверкой ревизии `SaveEditorDraft`, предупреждением о несохранённых правках и клиентской выгрузкой черновика JSON).

### Фаза 5. ИИ-тренер (`/coach`)
* [x] `segments/pages/coach.go` (`GET /coach`, проверка возраста, однократное согласие, `POST /coach/ask`, `POST /coach/undo`, `POST /coach/report`, а также режим для родителей `POST /coach/parent`).

### Фаза 6. Удаление `doors`, `gox` и временных обходных решений
* [x] Удалены все `.gox` и `.x.go` файлы (`app.gox`, `components/`, `segments/pages/*.gox`, `segments/pages/*.x.go`).
* [x] Удалены обходные скрипты и код (`assets/early-controls.js`, `assets/editor-view.js`, перехват `a[data-d0c]` в `assets/app-bridge.js`, `browserSessions` в `main.go`, 15-минутный авто-reload из оболочки).
* [x] Обновлён `dev.sh` (сборка без `gox gen`) и очищены `go.mod` / `go.sum` от `github.com/doors-dev/doors` и `github.com/doors-dev/gox`.
* [x] Пройдены тесты `go test ./...`, `node --test assets/*.test.mjs`, экспорт `./dev.sh app-content` и полная сборка `go build ./...`.
