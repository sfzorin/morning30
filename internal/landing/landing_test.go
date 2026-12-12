package landing

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"morning30/internal/catalog"
	"morning30/internal/content"
	"morning30/internal/i18n"
)

// newMux mirrors the server: the app owns "/" and the agent API owns "/api/".
// Registration must not collide with either.
func newMux(t *testing.T) *http.ServeMux {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("app")) })
	Register(mux)
	return mux
}

func get(mux *http.ServeMux, method, path string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func TestEveryCoursePageInEveryLanguage(t *testing.T) {
	mux := newMux(t)
	for _, l := range i18n.Order {
		lang := string(l)
		rr := get(mux, "GET", IndexPath(lang))
		body := rr.Body.String()
		if rr.Code != http.StatusOK || !strings.Contains(body, `<html lang="`+i18n.BCP47(l)+`"`) {
			t.Fatalf("%s index: %d", lang, rr.Code)
		}
		for _, c := range content.Series30() {
			if !strings.Contains(body, `href="`+CoursePath(lang, c)+`"`) {
				t.Errorf("%s index does not link %s", lang, c.Key)
			}
			rr := get(mux, "GET", CoursePath(lang, c))
			page := rr.Body.String()
			if rr.Code != http.StatusOK {
				t.Fatalf("%s %s: %d", lang, c.Key, rr.Code)
			}
			for _, want := range []string{
				"<h1>" + escaped(c.Title[lang]) + "</h1>",
				`<link rel="canonical" href="` + Origin + CoursePath(lang, c) + `">`,
				`hreflang="x-default" href="` + Origin + CoursePath("en", c) + `"`,
				i18n.T(l, "landing.start"),
			} {
				if !strings.Contains(page, want) {
					t.Errorf("%s %s lacks %q", lang, c.Key, want)
				}
			}
			if n := strings.Count(page, `<link rel="alternate" hreflang=`); n != len(i18n.Order)+1 {
				t.Errorf("%s %s: %d alternates", lang, c.Key, n)
			}
			if n := strings.Count(page, `<summary>`); n != content.TotalDays {
				t.Errorf("%s %s: %d day rows", lang, c.Key, n)
			}
			// Every exercise is named in words, never by its internal id.
			for _, d := range c.Resolve().Days {
				for _, it := range d.Items {
					doc, _ := catalog.Builtin(it.ID)
					if name := doc.Content[lang].Name; name == "" || !strings.Contains(page, escaped(name)) {
						t.Errorf("%s %s: exercise %s is not named", lang, c.Key, it.ID)
					}
				}
			}
		}
	}
}

// A visitor can expand any day without starting a program or running JavaScript.
func TestPublicCourseShowsWorkoutPhasesAndDoses(t *testing.T) {
	const l = i18n.EN
	c, ok := content.CourseByKey("plank30")
	if !ok {
		t.Fatal("missing plank course")
	}
	body := get(newMux(t), "GET", CoursePath(string(l), c)).Body.String()
	if strings.Count(body, "<details open>") != 1 {
		t.Fatal("one day should be open on first visit")
	}
	cat := catalog.New("")
	r := c.Resolve()
	for _, number := range []int{1, 7, 30} {
		_, day, found := strings.Cut(body, `id="day-`+strconv.Itoa(number)+`">`)
		if !found {
			t.Fatalf("missing day %d", number)
		}
		day, _, _ = strings.Cut(day, "</details>")
		w := r.Workout(number, 0, pageRests)
		var phase content.Slot
		wantItems := 0
		for _, it := range w.Items {
			if it.Round > 1 {
				continue
			}
			if it.Slot != phase {
				title := i18n.T(l, "workout."+string(it.Slot))
				if it.Slot == content.Main {
					title += " · " + i18n.Tn(l, "fmt.rounds", content.MainRounds)
				}
				if !strings.Contains(day, "<h3>"+escaped(title)+"</h3>") {
					t.Fatalf("day %d lacks %s heading", number, it.Slot)
				}
				phase = it.Slot
			}
			name := cat.Name(l, it.ExerciseID)
			if !strings.Contains(day, "<li>"+escaped(dose(l, name, it))+"</li>") {
				t.Fatalf("day %d missing %q", number, name)
			}
			wantItems++
		}
		if n := strings.Count(day, "<li>"); n != wantItems {
			t.Fatalf("day %d has %d stations, want %d", number, n, wantItems)
		}
	}
}

// escaped renders text the way the page template does ("+" included).
func escaped(s string) string {
	return strings.ReplaceAll(template.HTMLEscapeString(s), "+", "&#43;")
}

func TestRoutesStayOutOfTheAppsWay(t *testing.T) {
	mux := newMux(t)
	if rr := get(mux, "GET", "/ru/courses/nope-in-30-days"); rr.Code != http.StatusNotFound {
		t.Errorf("unknown course: %d", rr.Code)
	}
	rr := get(mux, "GET", "/courses", "Accept-Language", "de-DE,de;q=0.9")
	if rr.Code != http.StatusFound || rr.Header().Get("Location") != "/de/courses" {
		t.Errorf("redirect: %d %q", rr.Code, rr.Header().Get("Location"))
	}
	// Pages never set cookies: no session is created by a visit.
	if rr := get(mux, "GET", "/en/courses/plank-in-30-days"); len(rr.Result().Cookies()) != 0 {
		t.Error("course page set a cookie")
	}
	for path, want := range map[string]string{"/": "app", "/settings": "app", "/xx/courses": "app", "/day/3": "app"} {
		if rr := get(mux, "GET", path); rr.Body.String() != want {
			t.Errorf("%s no longer reaches the app", path)
		}
	}
	if rr := get(mux, "GET", "/api/courses"); rr.Code != http.StatusTeapot {
		t.Errorf("/api/courses no longer reaches the agent API: %d", rr.Code)
	}
}

func TestSitemapURLs(t *testing.T) {
	urls := SitemapURLs()
	if want := len(i18n.Order) * (1 + len(content.Series30())); len(urls) != want {
		t.Fatalf("%d urls, want %d", len(urls), want)
	}
	mux := newMux(t)
	seen := map[string]bool{}
	for _, u := range urls {
		if seen[u] || !strings.HasPrefix(u, Origin+"/") {
			t.Errorf("bad url %s", u)
		}
		seen[u] = true
		if rr := get(mux, "GET", strings.TrimPrefix(u, Origin)); rr.Code != http.StatusOK {
			t.Errorf("%s: %d", u, rr.Code)
		}
	}
}

func TestPrivacyAndAssetLinks(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	for lang, want := range map[string]string{"ru": "Удалить аккаунт", "en": "Delete account", "ja": "Delete account"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/privacy", nil)
		req.Header.Set("Accept-Language", lang)
		mux.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("privacy %s: %d, missing %q", lang, rec.Code, want)
		}
	}
	t.Setenv("ANDROID_CERT_SHA256", "")
	empty := httptest.NewRecorder()
	mux.ServeHTTP(empty, httptest.NewRequest("GET", "/.well-known/assetlinks.json", nil))
	if empty.Body.String() != "[]" || empty.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("empty assetlinks: body=%q cache=%q", empty.Body.String(), empty.Header().Get("Cache-Control"))
	}
	t.Setenv("ANDROID_CERT_SHA256", "AA:BB")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/.well-known/assetlinks.json", nil))
	if !strings.Contains(rec.Body.String(), `"package_name":"com.morning30.app"`) || !strings.Contains(rec.Body.String(), "AA:BB") {
		t.Errorf("assetlinks: %s", rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=604800" {
		t.Errorf("assetlinks Cache-Control = %q, want public, max-age=604800", got)
	}
}

func TestStoreHelpPages(t *testing.T) {
	mux := newMux(t)
	for _, path := range []string{"/support", "/delete-account", "/privacy"} {
		for _, lang := range []string{"en", "ru"} {
			rec := get(mux, "GET", path+"?lang="+lang, "Accept-Language", "en")
			body := rec.Body.String()
			want := []string{`<html lang="` + lang + `"`, `rel="canonical" href="` + Origin + path + `"`, `href="mailto:info@dnn.cc"`, "Dannie LT UAB"}
			if path == "/privacy" {
				want = append(want, "UAB DANNIE LT", "305698163", "Kalvarijų g. 125, LT-08221 Vilnius")
			}
			if path == "/delete-account" {
				want = append(want, `href="/settings"`)
			}
			for _, text := range want {
				if rec.Code != http.StatusOK || !strings.Contains(body, text) {
					t.Errorf("%s (%s): %d, missing %q", path, lang, rec.Code, text)
				}
			}
		}
	}
}
