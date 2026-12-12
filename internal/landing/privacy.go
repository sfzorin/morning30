package landing

import (
	"encoding/json"
	"html/template"
	"net/http"
	"os"
	"strings"

	"morning30/internal/brand"
	"morning30/internal/i18n"
)

// Privacy policy (/privacy) and the Android app link file
// (/.well-known/assetlinks.json) — both required for the app stores.

type privacyText struct {
	Title, Updated string
	Sections       []privacySection
}

type privacySection struct {
	Heading string
	Body    []string
}

var privacyTexts = map[string]privacyText{
	"en": {
		Title:   "Privacy policy",
		Updated: "Last updated: 12 December 2026",
		Sections: []privacySection{
			{"Who we are", []string{"morning30.com is a free, open-source home workout app (website and apps for iPhone and Android). The code is public at github.com/sfzorin/morning30.", "The app and website are operated by " + brand.LegalName + ", a Lithuanian company (company code " + brand.CompanyCode + "). Its registered address is " + brand.RegisteredAddress + ", Lithuania."}},
			{"What we store", []string{
				"If you register with a password, we store your email address, a one-way hash of your password, the name you enter and your chosen language.",
				"If you choose Sign in with Google, Google gives us your account identifier, verified email address and profile name. We use these to identify your morning30 account and restore your workout history on other devices. Your workouts and health profile stay in morning30 during sign-in.",
				"If Sign in with Apple is available on iPhone or iPad, the sign-in screen loads its button artwork from Apple. When you select Apple, we receive your app-specific Apple identifier and, when provided, your verified email, including a private relay address when you choose Hide My Email. We keep the refresh token encrypted so we can revoke access when you delete the account.",
				"If you continue without signing up: an anonymous guest account tied to a cookie on your device.",
				"For everyone: your settings (voice, figure, rest times, difficulty, rounds), your programs and your own exercises, and the days you worked out, so the app can show your streak and continue your program.",
				"If you fill in \"About you\" or take the fitness test: your year and month of birth, height, weight, what bothers you (back, knees, blood pressure, feet) and your test results. We use these details to calculate your fitness score, which takes your weight into account, and to recommend a program and an appropriate load. Adults can also share their own details in the optional coach chat.",
				"A session cookie that keeps you signed in. The app does not sell data or use advertising, analytics or tracking cookies.",
			}},
			{"On your phone", []string{
				"The apps keep the morning reminder time on your phone and schedule the notification there. Older Android app versions also include this time in the URL when opening morning30.com.",
				"Voice cues are spoken by your phone's built-in speech engine.",
				"With your permission the iPhone app writes a finished workout to Apple Health. On Android, tap Save to Health Connect on the completion screen to export that workout. The record includes the start, end and type. The app can include your program title when writing the workout. It cannot read records from Apple Health or Health Connect. Health export is available for general programs when the profile is marked as the user's own and lists an age of 18 or older. You can manage or delete exported records in the health app.",
			}},
			{"AI coach", []string{"The first time you open the adult chat, it asks for permission to share data and names the AI services that will receive it. It asks again if those services change. Sending a message shares that message, recent chat, profile name, current program, workout progress, fitness index and any age, height, weight or health concerns you entered. The providers use this information to generate an answer and suggest program edits. Leave the coach to stop sending new messages. We store the conversation with your program. Reporting a reply saves it for developer review."}},
			{"How long we keep it", []string{"Until you delete your account. You can do that at any time in Settings → Delete account, on the website and in the apps. Deleting removes your account, profile and workout history from our database at once. If you signed in with Apple, we retain an encrypted token and a one-way identifier until Apple accepts its revocation, retrying if the service is unavailable."}},
			{"Health information", []string{"Workouts, notes about how they went and your fitness answers are used only to run the app for you. This is a general fitness app, not a medical device. It does not diagnose or treat conditions. Consult a qualified healthcare professional about medical concerns or before starting exercise for a health condition."}},
			{"Children", []string{"Programs for children are meant to be used with a parent. If you enter a child’s details or fitness results, we store them with the account used for the program, including guest accounts. Personalized chat is available with permission for general programs when the user’s own profile lists an age of 18 or older. In a children’s program a parent can request an exercise replacement. The AI service receives a preset goal and exercise options from the public catalog. The child’s profile, program, history and health information stay in morning30. Reducing repetitions or time uses no AI service. People can skip the age question and still use the workouts. Parents can delete this information by deleting the account."}},
			{"Contact", []string{"For privacy questions or requests, contact us using the email below."}},
		},
	},
	"ru": {
		Title:   "Политика конфиденциальности",
		Updated: "Обновлено 12 декабря 2026 г.",
		Sections: []privacySection{
			{"Кто мы", []string{"morning30.com — бесплатное приложение с открытым кодом для домашних тренировок: сайт и приложения для iPhone и Android. Код открыт на github.com/sfzorin/morning30.", "Приложением и сайтом управляет литовская компания " + brand.LegalName + ". Регистрационный код компании " + brand.CompanyCode + ". Юридический адрес: " + brand.RegisteredAddress + ", Литва."}},
			{"Что мы храним", []string{
				"При регистрации с паролем мы сохраняем вашу электронную почту, необратимый хеш пароля, указанное имя и выбранный язык.",
				"При входе через Google мы получаем от Google идентификатор аккаунта, подтверждённую почту и имя профиля. Эти сведения позволяют открыть ваш аккаунт morning30 и историю тренировок на другом устройстве. При входе тренировки и сведения о здоровье остаются в morning30.",
				"Если на iPhone или iPad доступен вход с Apple, изображение кнопки входа загружается с сервера Apple. При выборе этого способа мы получаем идентификатор пользователя для данного приложения и, если Apple её предоставляет, подтверждённую почту. Если вы скрываете свою почту, Apple предоставляет адрес-посредник. Мы храним токен в зашифрованном виде, чтобы отозвать доступ при удалении аккаунта.",
				"Если вы занимаетесь без регистрации: анонимный гостевой аккаунт, привязанный к cookie на вашем устройстве.",
				"Для всех: ваши настройки (голос, фигура, паузы, сложность, круги), ваши программы и свои упражнения, а также дни тренировок — чтобы показывать серию и продолжать программу.",
				"Если вы заполнили «О себе» или прошли тест формы: год и месяц рождения, рост, вес, что беспокоит (спина, колени, давление, стопы) и результаты теста. По ним мы считаем оценку формы с учётом веса, подбираем программу и нагрузку. Взрослый пользователь также может разрешить передачу своих данных в чат с ИИ-тренером.",
				"Cookie сессии, чтобы вы оставались в аккаунте. Мы не продаём данные и не используем рекламу, аналитику или следящие cookie.",
			}},
			{"На вашем телефоне", []string{
				"Время утреннего напоминания хранится на телефоне, и уведомление планирует сам телефон. В более ранних версиях приложения для Android время напоминания также передаётся в адресе при открытии morning30.com.",
				"Голосовые подсказки произносит встроенный синтезатор речи телефона.",
				"С вашего разрешения приложение на iPhone записывает завершённую тренировку в «Здоровье». На Android нажмите «Сохранить в Health Connect» после окончания тренировки. Запись содержит время начала и окончания и вид тренировки. Запись также может содержать название вашей программы. Приложение не читает записи из «Здоровья» или Health Connect. Запись тренировок доступна для общих программ, когда пользователь выбрал профиль для себя и указал возраст от 18 лет. Ранее записанные тренировки можно удалить в соответствующем приложении.",
			}},
			{"ИИ-тренер", []string{"При открытии чата для взрослых тренер запрашивает разрешение на передачу данных и показывает, какие ИИ-сервисы их получат. Когда вы отправляете сообщение, им передаются его текст, недавняя переписка, имя из профиля, текущая программа, прогресс, индекс формы и указанные вами возраст, рост, вес и жалобы на здоровье. По этим данным сервисы готовят ответ и предлагают изменения в программе. Закройте чат, чтобы прекратить отправку новых сообщений. Мы храним переписку вместе с программой. Если вы пожалуетесь на ответ, мы сохраним его для проверки разработчиком."}},
			{"Сколько мы храним данные", []string{"Пока вы не удалите аккаунт. Это можно сделать в любой момент: Настройки → Удалить аккаунт, на сайте и в приложениях. Аккаунт, профиль и история тренировок сразу удаляются из нашей базы. Если вы входили через Apple, до отзыва доступа мы сохраняем зашифрованный токен и хеш идентификатора. Если сервер Apple недоступен, мы повторяем запрос."}},
			{"Данные о здоровье", []string{"Тренировки, отметки о самочувствии и ответы о себе используются только для работы приложения. Это приложение для общей физической подготовки. Оно не является медицинским изделием и не предназначено для диагностики или лечения. Если вас беспокоит здоровье или вы выбираете упражнения при заболевании, проконсультируйтесь с врачом."}},
			{"Дети", []string{"Детские программы рассчитаны на занятия вместе с родителями. Если вы указываете данные ребёнка или результаты его теста, они сохраняются в аккаунте, с которого вы занимаетесь, в том числе в гостевом. Персональный чат доступен с согласия пользователя в общей программе, если в его собственном профиле указан возраст от 18 лет. В детской программе родитель может запросить замену упражнения. ИИ-сервис получает выбранную задачу и варианты упражнений из общего каталога. Профиль ребёнка, его программа, история и сведения о здоровье остаются в morning30. Уменьшение числа повторений или времени выполняется без обращения к ИИ-сервису. Возраст можно пропустить и продолжить заниматься. Родитель может удалить эти сведения вместе с аккаунтом."}},
			{"Связь", []string{"По вопросам конфиденциальности напишите нам по адресу ниже."}},
		},
	},
}

type infoLink struct {
	Label string
	URL   string
}

var deletionTexts = map[string]privacyText{
	"en": {Title: "Delete your morning30.com account", Sections: []privacySection{
		{"Delete your account online or in the app", []string{
			"Open Settings using the link on this page. If asked, log in to the account you want to delete. For a guest account, use the same app or browser where you trained.",
			"Tap Delete account, then Yes, delete. You will return to the login screen.",
		}},
		{"What is deleted", []string{"We immediately remove your account, profile, programs, exercises, fitness results, workout history, coach conversations, reports and sessions from our active database. To remove workouts you exported to Apple Health or Health Connect, open that service separately."}},
		{"If you cannot sign in", []string{"Email support from your registered email address and ask to delete your morning30.com account. Do not include your password. Guest accounts have no registered email. If you lose the guest session, we may be unable to identify it."}},
	}},
	"ru": {Title: "Удаление аккаунта morning30.com", Sections: []privacySection{
		{"Как удалить аккаунт на сайте или в приложении", []string{
			"Перейдите в настройки по ссылке на этой странице. Если появится экран входа, войдите в аккаунт, который хотите удалить. Для гостевого аккаунта откройте то приложение или тот браузер, где вы занимались.",
			"Нажмите «Удалить аккаунт», затем «Да, удалить». Откроется экран входа.",
		}},
		{"Что будет удалено", []string{"Мы сразу удалим из рабочей базы аккаунт, профиль, программы, упражнения, результаты тестов, историю тренировок, переписку с тренером, жалобы и сеансы входа. Записи, которые вы экспортировали в «Здоровье» или Health Connect, можно отдельно удалить в соответствующем приложении."}},
		{"Если не получается войти", []string{"Напишите в поддержку с адреса, использованного при регистрации, и попросите удалить аккаунт morning30.com. Пароль указывать не нужно. У гостевого аккаунта нет почты. Если сеанс гостя утрачен, мы не всегда можем найти такой аккаунт."}},
	}},
}

var supportTexts = map[string]privacyText{
	"en": {Title: "morning30.com support", Sections: []privacySection{
		{"Contact the developer", []string{"Email us for help with workouts, sign-in, privacy or an account deletion request. If something went wrong, tell us which screen you were using and what happened. Please keep passwords and health details out of your message."}},
		{"About the workouts", []string{"Morning30 is a general fitness app, not a medical device. For symptoms or advice about exercising with a medical condition, consult a qualified healthcare professional."}},
	}},
	"ru": {Title: "Поддержка morning30.com", Sections: []privacySection{
		{"Связаться с разработчиком", []string{"Если нужна помощь с тренировками, входом, конфиденциальностью или удалением аккаунта, напишите нам. Если что-то пошло не так, укажите, на каком экране это произошло и что вы увидели. Не включайте в письмо пароль или данные о здоровье."}},
		{"О тренировках", []string{"Morning30 предназначено для общей физической подготовки и не является медицинским изделием. Если у вас есть симптомы или вы выбираете нагрузку при заболевании, проконсультируйтесь с врачом."}},
	}},
}

var privacyTmpl = template.Must(template.New("privacy").Parse(`<!doctype html>
<html lang="{{.Lang}}" dir="{{.Dir}}"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>{{.Text.Title}} — morning30.com</title>
<link rel="canonical" href="` + Origin + `{{.Path}}">
<link rel="icon" type="image/svg+xml" href="/static/icon.svg">
<link rel="icon" type="image/png" sizes="192x192" href="/static/icon-192.png">
<style>
body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;line-height:1.6;margin:0}
main{max-width:680px;margin:0 auto;padding:0 max(16px,env(safe-area-inset-right)) max(24px,env(safe-area-inset-bottom)) max(16px,env(safe-area-inset-left))}
.info-head{position:sticky;top:0;z-index:1;display:flex;align-items:center;gap:12px;padding:calc(8px + env(safe-area-inset-top)) 0 8px;background:#0f172a;border-bottom:1px solid #334155}
.info-head a{display:grid;place-items:center;min-width:44px;height:44px;border-radius:50%;color:#e2e8f0;background:#1e293b}
.info-head h1{margin:0;font-size:1.25rem;line-height:1.25;overflow-wrap:anywhere}
h2{font-size:18px;margin-top:28px}a{color:#fb923c}.muted{color:#94a3b8}</style>
</head><body><main>
<header class="info-head">
<a href="/" aria-label="{{.Back}}"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="m15 5-7 7 7 7"/></svg></a>
<h1>{{.Text.Title}}</h1>
</header>
{{if .Text.Updated}}<p class="muted">{{.Text.Updated}}</p>{{end}}
{{if eq .Path "/delete-account"}}<p><a href="/settings">{{.Settings}}</a></p>{{end}}
{{range .Text.Sections}}<h2>{{.Heading}}</h2>{{range .Body}}<p>{{.}}</p>{{end}}{{end}}
<p>` + brand.Publisher + ` · <a href="mailto:` + brand.Contact + `">` + brand.Contact + `</a></p>
<nav>{{range .Links}}<p><a href="{{.URL}}">{{.Label}}</a></p>{{end}}</nav>
</main><script>
const backLink = document.querySelector('.info-head a');
if (document.referrer && history.length > 1 && new URL(document.referrer).origin === location.origin) {
  backLink.addEventListener('click', event => {
    if (event.button === 0 && !event.ctrlKey && !event.metaKey && !event.shiftKey && !event.altKey) {
      event.preventDefault();
      history.back();
    }
  });
}
</script></body></html>`))

func serveAppInfo(w http.ResponseWriter, r *http.Request) {
	lang := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"))
	if q := r.URL.Query().Get("lang"); q != "" {
		lang = i18n.Parse(q)
	}
	if lang != i18n.RU {
		lang = i18n.EN
	}
	language := string(lang)
	text := privacyTexts[language]
	links := []infoLink{}
	switch r.URL.Path {
	case "/delete-account":
		text = deletionTexts[language]
	case "/support":
		text = supportTexts[language]
	}
	for _, link := range []infoLink{
		{deletionTexts[language].Title, "/delete-account"},
		{supportTexts[language].Title, "/support"},
		{privacyTexts[language].Title, "/privacy"},
	} {
		if link.URL != r.URL.Path {
			link.URL += "?lang=" + language
			links = append(links, link)
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Vary", "Accept-Language")
	_ = privacyTmpl.Execute(w, map[string]any{"Lang": language, "Dir": i18n.Dir(lang), "Path": r.URL.Path, "Text": text, "Links": links, "Settings": i18n.T(lang, "nav.settings"), "Back": i18n.T(lang, "workout.prev")})
}

// serveAssetLinks proves to Android that the app and the site belong together,
// so the app can open the site full screen. ANDROID_CERT_SHA256 holds the
// signing certificate fingerprints (comma-separated) from Google Play.
func serveAssetLinks(w http.ResponseWriter, _ *http.Request) {
	pkg := strings.TrimSpace(os.Getenv("ANDROID_PACKAGE"))
	if pkg == "" {
		pkg = "com.morning30.app"
	}
	var prints []string
	for _, p := range strings.Split(os.Getenv("ANDROID_CERT_SHA256"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			prints = append(prints, p)
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if len(prints) == 0 {
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write([]byte("[]"))
		return
	}
	// Google's Digital Asset Links service derives its verification maxAge from
	// Cache-Control; without it, Android re-verifies after an hour and networks
	// that drop or stall the check trigger TWA QualityEnforcer after ~30 s.
	w.Header().Set("Cache-Control", "public, max-age=604800")
	_ = json.NewEncoder(w).Encode([]map[string]any{{
		"relation": []string{"delegate_permission/common.handle_all_urls"},
		"target":   map[string]any{"namespace": "android_app", "package_name": pkg, "sha256_cert_fingerprints": prints},
	}})
}
