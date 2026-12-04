"""Generate the eight Google Play phone screenshots from a private local morning30 instance.

Requires Go, Python with Pillow and Playwright, a Chromium installation, and fonts
for the target languages. CHROME_BIN selects the browser executable. On macOS
the design uses Montserrat and the native CJK, Arabic, Hebrew and Thai fonts.
From the repository root:
    python3 apps/android/play-tools/gallery.py all
    python3 apps/android/play-tools/gallery.py install
The first command writes captures, previews and final PNGs to apps/build/play-gallery-v2.
The second verifies the PNGs, installs them in the Play listings and makes an upload
directory containing unique filenames. An optional locale list limits either command.
The calendar and account are local demonstration data. The exercise art is the same
as in the shipped app. No production data or credentials are required.
"""

import argparse
import base64
import concurrent.futures
import datetime as dt
import html
import io
import json
import os
import secrets
import shutil
import socket
import sqlite3
import subprocess
import tempfile
import time
import urllib.request
from pathlib import Path

from PIL import Image, ImageDraw
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[3]
TOOLS = Path(__file__).resolve().parent
STORE = ROOT / "apps/android/play"
CHROME = (
    os.environ.get("CHROME_BIN")
    or shutil.which("chromium")
    or "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
)
NAMES = [
    "1-home",
    "2-programs",
    "3-today",
    "4-workout",
    "5-technique",
    "6-rest",
    "7-library",
    "8-calendar",
]
LANG = {"iw-IL": "he", "no-NO": "nb", "zh-CN": "zh", "zh-TW": "zh-hant"}
BCP = {
    "iw-IL": "he-IL",
    "no-NO": "nb-NO",
    "ro": "ro-RO",
    "id": "id-ID",
    "th": "th-TH",
    "vi": "vi-VN",
    "fa": "fa-IR",
}
UA = "Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Mobile Safari/537.36"
BG = "#0f172a"


def get_language(locale):
    return LANG.get(locale, locale.split("-")[0])


def start_server(work):
    # Bind the fixture server to loopback, preserving the production application.
    original = ROOT / "main.go"
    source = original.read_text()
    needle = "http.ListenAndServe(addr, mux)"
    if needle not in source:
        raise RuntimeError(
            "Review the local bind against main.go before using the capture fixture"
        )
    overlay_main = work / "main.go"
    overlay_main.write_text(
        source.replace(needle, 'http.ListenAndServe("127.0.0.1"+addr, mux)')
    )
    overlay = work / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(original): str(overlay_main)}}))
    binary = work / "morning30"
    subprocess.run(
        ["go", "build", "-overlay", str(overlay), "-o", str(binary), "."],
        cwd=ROOT,
        check=True,
    )
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        port = s.getsockname()[1]
    origin = f"http://127.0.0.1:{port}"
    database = work / "gallery.sqlite"
    env = dict(os.environ, MORNING_DB=str(database), PORT=str(port))
    for key in (
        "AI_API_KEY",
        "GOOGLE_CLIENT_ID",
        "GOOGLE_CLIENT_SECRET",
        "APPLE_TEAM_ID",
        "APPLE_KEY_ID",
        "APPLE_PRIVATE_KEY",
        "APPLE_TOKEN_ENCRYPTION_KEY",
    ):
        env.pop(key, None)
    proc = subprocess.Popen(
        [str(binary)],
        cwd=ROOT,
        env=env,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    try:
        for _ in range(120):
            if proc.poll() is not None:
                raise RuntimeError("Local fixture server stopped")
            try:
                urllib.request.urlopen(origin + "/privacy", timeout=0.5).close()
                return proc, origin, database
            except OSError:
                time.sleep(0.2)
        raise RuntimeError("Local fixture did not start")
    except BaseException:
        proc.terminate()
        proc.wait()
        raise


def sample_account(db, locale):
    token = secrets.token_urlsafe(32)
    today = dt.date.today()
    with sqlite3.connect(db, timeout=25) as conn:
        user = conn.execute(
            """INSERT INTO users(email,pass_hash,lang,sex,rest_warmup,rest_cooldown,
            active_program,safety_ack) VALUES(?, '', ?, 'f', 15, 10, 'demo', 1)""",
            (token + "@example.invalid", get_language(locale)),
        ).lastrowid
        conn.execute(
            "INSERT INTO fitness_profiles(user_id,age,child,updated_at) VALUES (?,32,0,datetime('now'))",
            (user,),
        )
        conn.executemany(
            "INSERT INTO activity(user_id, done_on) VALUES (?,?)",
            [
                (user, (today - dt.timedelta(days=n)).isoformat())
                for n in (1, 2, 3, 5, 7, 8, 10, 13, 14, 16)
            ],
        )
        conn.execute(
            "INSERT INTO sessions(token,user_id,expires_at) VALUES (?,?,?)",
            (token, user, int(time.time()) + 3600),
        )
    return token


def capture(browser, url, token, locale, folder):
    folder.mkdir(exist_ok=True, parents=True)
    ctx = browser.new_context(
        viewport={"width": 400, "height": 850},
        device_scale_factor=2.5,
        is_mobile=True,
        has_touch=True,
        user_agent=UA,
        locale=BCP.get(locale, locale),
        service_workers="block",
        reduced_motion="reduce",
    )
    ctx.add_cookies(
        [
            {
                "name": "session",
                "value": token,
                "url": url,
                "httpOnly": True,
                "sameSite": "Lax",
            }
        ]
    )
    page = ctx.new_page()
    page.set_default_timeout(10000)

    def load(path, selector):
        page.goto(url + path, wait_until="domcontentloaded")
        page.locator(selector).first.wait_for(state="visible")
        app_lang = page.locator(".app-lang").get_attribute("lang").lower()
        expected = BCP.get(locale, locale).lower()
        if app_lang != expected:
            raise ValueError(f"{locale}: UI locale {app_lang} != {expected}")

    def shot(name, selector=None):
        page.evaluate("document.fonts.ready")
        page.evaluate(
            """async () => { await Promise.all([...document.images].filter(i=>i.currentSrc && i.getBoundingClientRect().top < innerHeight+300).map(i => i.decode().catch(()=>{}))); }"""
        )
        target = page.locator(selector).first if selector else page
        target.screenshot(path=str(folder / (name + ".png")), timeout=20000)

    def crop_group(name, selectors, margin=12):
        page.evaluate("document.fonts.ready")
        page.evaluate("new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))")
        bounds = page.evaluate(
            """selectors => {const boxes=selectors.map(s=>document.querySelector(s).getBoundingClientRect());return [Math.min(...boxes.map(b=>b.top)),Math.max(...boxes.map(b=>b.bottom))];}""",
            selectors,
        )
        top = max(0, int(bounds[0] - margin))
        bottom = min(850, int(bounds[1] + margin + 1))
        if bottom <= top:
            raise ValueError("Invalid visible crop: " + name)
        # Playwright's clip is in document coordinates. Bound the screenshot
        # against viewport pixels, since tapping can scroll a mobile visual viewport.
        with Image.open(io.BytesIO(page.screenshot())) as visible:
            scale = visible.width / 400
            visible.crop(
                (0, round(top * scale), visible.width, round(bottom * scale))
            ).save(folder / (name + ".png"))

    try:
        load("/", ".hero")
        shot("hero", ".hero")
        shot("calendar", ".calendar")
        shot("streak", ".streak-row")
        load("/programs", ".prog-row")
        crop_group("program-menu", [".lib-head", ".prog-row:nth-child(2)"])
        load("/today", ".lib-item-name")
        shot("today")
        load("/library", ".lib-item-name")
        locale_ui = json.loads(
            (
                ROOT / "internal/i18n/locales" / (get_language(locale) + ".json")
            ).read_text()
        )["ui"]
        group = locale_ui["grp.balance"]
        page.get_by_role("button", name=group, exact=True).click()
        page.locator(".chips .chip.on").filter(has_text=group).wait_for()
        page.locator(".lib-item-name").first.wait_for()
        shot("library")
        load("/day/1", ".rest-skip")
        page.locator(".rest-skip").click()
        # Advance to the standing torso rotations using the actual player controls.
        for _ in range(2):
            page.locator(".ctl-skip").click()
            page.locator(".rest-skip").click()
        page.locator(".ex-name").wait_for()
        crop_group("form-focus", [".ex-visual", ".ex-name", ".ex-value"], 0)
        crop_group("work-controls", [".ctl-done", ".controls"])
        page.locator(".ex-name").click()
        page.locator(".info-card").wait_for()
        for section in ("how", "correct", "wrong"):
            shot("tech-" + section, ".info-" + section + "-sec")
        page.locator(".info-close").click()
        page.locator(".ctl-skip").click()
        page.locator(".rest-overlay:not(.hidden)").wait_for()
        crop_group(
            "rest-focus",
            [
                ".rest-index",
                ".rest-title",
                ".rest-count",
                ".rest-next",
                ".rest-actions",
            ],
            24,
        )
    finally:
        ctx.close()


def run_capture(locales, build, jobs):
    with tempfile.TemporaryDirectory(prefix="morning30-play-") as temp:
        proc, origin, database = start_server(Path(temp))
        try:

            def worker(locale):
                target = build / "captures" / locale
                for attempt in range(2):
                    try:
                        with sync_playwright() as pw:
                            browser = pw.chromium.launch(
                                executable_path=CHROME,
                                headless=True,
                                args=[
                                    "--disable-background-networking",
                                    "--disable-sync",
                                    "--disable-component-update",
                                ],
                            )
                            try:
                                capture(
                                    browser,
                                    origin,
                                    sample_account(database, locale),
                                    locale,
                                    target,
                                )
                            finally:
                                browser.close()
                        print("Captured", locale, flush=True)
                        return
                    except Exception:
                        if attempt:
                            raise

            with concurrent.futures.ThreadPoolExecutor(max_workers=jobs) as pool:
                list(pool.map(worker, locales))
        finally:
            proc.terminate()
            proc.wait()


def data_uri(file):
    kind = {
        ".png": "image/png",
        ".webp": "image/webp",
        ".jpg": "image/jpeg",
        ".svg": "image/svg+xml",
    }[file.suffix]
    return f"data:{kind};base64," + base64.b64encode(file.read_bytes()).decode("ascii")


def labels():
    import csv

    with (TOOLS / "headlines.tsv").open() as f:
        rows = list(csv.reader(f, delimiter="\t"))
    data = {r[0]: r[1:] for r in rows[1:]}
    if len(data) != 28 or any(len(v) != 8 or not all(v) for v in data.values()):
        raise ValueError("Expected eight complete titles per Play locale")
    return data


def board(locale, i, headline, captures):
    """Design coordinates are at the final 1080×1920 Play pixel size."""
    lang = get_language(locale)
    rtl = lang in ("fa", "he", "ar")
    direction = "rtl" if rtl else "ltr"
    font = {
        "ar": '"Geeza Pro","Noto Sans Arabic",sans-serif',
        "fa": '"Geeza Pro","Noto Sans Arabic",sans-serif',
        "he": '"Arial Hebrew","Noto Sans Hebrew",sans-serif',
        "ja": '"Hiragino Kaku Gothic ProN","Noto Sans JP",sans-serif',
        "ko": '"Apple SD Gothic Neo","Noto Sans KR",sans-serif',
        "zh": '"PingFang SC","Noto Sans CJK SC",sans-serif',
        "zh-hant": '"PingFang TC","Noto Sans CJK TC",sans-serif',
        "th": '"Thonburi","Noto Sans Thai",sans-serif',
    }.get(lang, '"Montserrat","Avenir Next",Arial,sans-serif')
    space = (
        "normal"
        if lang in ("fa", "he", "ar", "ja", "ko", "zh", "zh-hant", "th")
        else "-.048em"
    )
    source = ROOT / "assets/static/exercise-art/v1"
    palette = [
        "#fbf2e4",
        "#152437",
        "#ffcf90",
        "#111c2d",
        "#f5f0e5",
        "#e8c088",
        "#faf2e7",
        "#102334",
    ]
    foreground = "white" if i in (1, 3, 7) else "#172333"
    box = []

    def piece(x, y, w, h, content, extra="", classes=""):
        box.append(
            f'<div class="piece {classes}" style="left:{x}px;top:{y}px;width:{w}px;height:{h}px;{extra}">{content}</div>'
        )

    def picture(
        file,
        x,
        y,
        w,
        h,
        *,
        fit="cover",
        position="center",
        radius=0,
        shadow=False,
        bg="",
        art=False,
    ):
        if isinstance(file, str):
            file = captures / (file + ".png")
        style = f"object-fit:{fit};object-position:{position};"
        if art:
            style += "mix-blend-mode:multiply;"
        frame_style = f"border-radius:{radius}px;overflow:hidden;"
        if bg:
            frame_style += f"background:{bg};"
        if shadow:
            frame_style += "box-shadow:0 24px 52px #1524372b,0 2px 3px #15243722;"
        piece(
            x,
            y,
            w,
            h,
            f'<img style="{style}" src="{data_uri(file)}" alt="">',
            frame_style,
        )

    def real(file, x, y, w, h=None, radius=34, shadow=True):
        # Exact displayed pixels. Crops only when a fixed-height viewport is specified.
        dimensions = Image.open(captures / (file + ".png")).size
        natural = round(dimensions[1] * w / dimensions[0])
        h = natural if h is None else h
        piece(
            x,
            y,
            w,
            h,
            f'<img style="width:100%;height:auto;display:block" src="{data_uri(captures / (file + ".png"))}" alt="">',
            f"background:{BG};border-radius:{radius}px;overflow:hidden;"
            + ("box-shadow:0 24px 56px #14223735;" if shadow else ""),
        )

    def fit_section(file, y, max_width, max_height, radius=34, shadow=True):
        with Image.open(captures / (file + ".png")) as raw:
            width = min(max_width, int(max_height * raw.width / raw.height))
        real(file, (1080 - width) // 2, y, width, None, radius, shadow)

    def brand(x, y, white=False):
        sign = data_uri(ROOT / "assets/static/icon.svg")
        piece(
            x,
            y,
            425,
            72,
            f'<img src="{sign}"><b>morning30</b>',
            f"color:{'white' if white else '#172333'};",
            "brand",
        )

    # The fly-out cards are unmodified sections of the actual localized UI.
    def title(y, height, size, width=936, x=72):
        # Copy editors can mark a phrase boundary for scripts without spaces.
        lines = "<br>".join(html.escape(part) for part in headline.split("|"))
        piece(
            x,
            y,
            width,
            height,
            f'<h1 dir="{direction}" data-max="{size}">{lines}</h1>',
            f"color:{foreground};letter-spacing:{space};text-align:{'right' if rtl else 'left'};",
            "title",
        )

    def pose(file, x, y, w, h):
        picture(source / (file + ".webp"), x, y, w, h, fit="contain", art=True)

    if i == 0:
        # The lead illustration is the original artwork on morning30's Play banner.
        piece(144, 445, 902, 902, "", "border-radius:50%;background:#f7ce97;")
        pose("BL03/f/still", 5, 431, 1070, 936)
        brand(70, 52)
        title(158, 300, 132)
        fit_section("hero", 1312, 952, 562, 45)
    elif i == 1:
        brand(70, 56, True)
        title(158, 267, 128)
        # Physical movement fills the band. The chooser itself is shown at full width.
        piece(0, 460, 1080, 414, "", "background:#f8f2e8")
        pose("C09/m/still", 6, 475, 374, 375)
        pose("BL03/f/still", 353, 475, 374, 375)
        pose("L20/m/still", 705, 475, 374, 375)
        fit_section("program-menu", 851, 980, 1026, 40)
    elif i == 2:
        brand(70, 56)
        title(166, 315, 130)
        real("today", 59, 506, 962, 1450, 43, True)
    elif i == 3:
        brand(70, 54, True)
        title(153, 340, 128)
        real("form-focus", 12, 505, 1056, None, 28, False)
        real("work-controls", 42, 1504, 996, None, 28, False)
    elif i == 4:
        brand(70, 54)
        title(157, 322, 132)
        # Three actual animation frames from the exercise shown in the player.
        sprite = Image.open(source / "W03/f/movement.webp").convert("RGB")
        assert sprite.width == 3 * sprite.height
        for col in range(3):
            frame = sprite.crop(
                (col * sprite.height, 0, (col + 1) * sprite.height, sprite.height)
            )
            data = io.BytesIO()
            frame.save(data, format="WEBP", quality=95)
            src = "data:image/webp;base64," + base64.b64encode(data.getvalue()).decode()
            xx = (2 - col if rtl else col) * 360
            piece(
                xx,
                494,
                360,
                428,
                f'<img style="object-fit:cover;mix-blend-mode:multiply;" src="{src}" alt="">',
                "background:#f5f0e5",
            )
        # Enlarged original technique sheet. The screenshot starts below the duplicated pose.
        # These three untouched UI sections have their own measured heights.
        # Layout them together so that no heading or line is sliced by a crop.
        blocks = ["tech-how", "tech-correct", "tech-wrong"]
        sizes = [Image.open(captures / (f + ".png")).size for f in blocks]
        scale = min(952 / max(w for w, h in sizes), 922 / sum(h for w, h in sizes))
        htotal = round(sum(h for w, h in sizes) * scale)
        y0 = 960
        piece(
            48,
            y0 - 24,
            984,
            htotal + 62,
            "",
            "background:#1e293b;border-radius:40px;box-shadow:0 20px 50px #18233424;",
        )
        y = y0
        for f, (w, h) in zip(blocks, sizes):
            width = round(w * scale)
            real(f, (1080 - width) // 2, y, width, None, 0, False)
            y += round(h * scale)
    elif i == 5:
        brand(70, 54)
        title(154, 304, 136)
        # A real rest clock and next-exercise preview, enlarged as a single card.
        piece(-80, 543, 1240, 1240, "", "border:3px solid #fff6e480;border-radius:50%;")
        piece(
            -194, 429, 1468, 1468, "", "border:2px solid #fff6e465;border-radius:50%;"
        )
        real("rest-focus", 45, 570, 990, None, 46, True)
        pose("CD07/f/still", 180, 1420, 720, 515)
    elif i == 6:
        brand(70, 54)
        title(149, 310, 130)
        real("library", 55, 480, 970, 1460, 42, True)
    else:
        brand(70, 54, True)
        title(151, 289, 127)
        real("streak", 60, 468, 948, None, 37, True)
        real("calendar", 100, 679, 880, None, 40, True)
        # End on the app's home action, tying the calendar back to the next workout.
        fit_section("hero", 1460, 792, 416, 36, False)
    style = f"""*{{box-sizing:border-box}}html,body{{margin:0;width:1080px;height:1920px;overflow:hidden}}
body{{background:{palette[i]};position:relative}}.piece{{position:absolute;}}
.piece img{{display:block;width:100%;height:100%}}.brand{{display:flex;align-items:center;gap:19px;direction:ltr}}
.brand img{{display:block;width:65px;height:65px;border-radius:19px}}
.brand b{{font:750 54px/1 'Montserrat','Avenir Next',sans-serif;letter-spacing:-3px}}
.title h1{{font-family:{font};font-weight:800;line-height:1.06;margin:0;overflow-wrap:normal;text-wrap:balance;}}
"""
    if lang == "ko":
        style += ".title h1{word-break:keep-all}"
    return f'<!doctype html><html lang="{BCP.get(locale, locale)}"><head><meta charset="utf-8"><style>{style}</style></head><body>{"".join(box)}</body></html>'


def paint(browser, locale, records, captures, dest):
    out = dest / locale / "phone"
    out.mkdir(parents=True, exist_ok=True)
    ctx = browser.new_context(
        viewport={"width": 1080, "height": 1920},
        device_scale_factor=1,
        locale=BCP.get(locale, locale),
    )
    page = ctx.new_page()
    title_sizes = []
    try:
        for idx, name in enumerate(NAMES):
            page.set_content(
                board(locale, idx, records[locale][idx], captures / locale),
                wait_until="load",
            )
            size = page.evaluate("""async () => {
              await Promise.all([...document.images].map(x=>x.decode()));
              await document.fonts.ready;
              const h=document.querySelector('h1'), section=h.parentElement;
              let size=Number(h.dataset.max);
              while(size>=53) {
                h.style.fontSize=size+'px';
                if(h.scrollHeight<=section.clientHeight && h.scrollWidth<=section.clientWidth+1) return size;
                size--;
              }
              throw new Error('Title does not fit');
            }""")
            title_sizes.append(size)
            with Image.open(io.BytesIO(page.screenshot())) as im:
                assert im.size == (1080, 1920)
                im.convert("RGB").save(out / (name + ".png"), compress_level=7)
    finally:
        ctx.close()
    print("Rendered", locale, "headline px", title_sizes, flush=True)


def run_render(locales, build, jobs, dest):
    records = labels()

    def worker(locale):
        with sync_playwright() as pw:
            browser = pw.chromium.launch(
                executable_path=CHROME,
                headless=True,
                args=[
                    "--disable-background-networking",
                    "--disable-sync",
                    "--disable-component-update",
                ],
            )
            try:
                paint(browser, locale, records, build / "captures", dest)
            finally:
                browser.close()

    with concurrent.futures.ThreadPoolExecutor(max_workers=jobs) as pool:
        list(pool.map(worker, locales))


def contact(locales, dest, build):
    (build / "contact").mkdir(parents=True, exist_ok=True)
    for locale in locales:
        sheet = Image.new("RGB", (8 * 182 + 18, 365), "#e1dfdb")
        for i, n in enumerate(NAMES):
            photo = Image.open(dest / locale / "phone" / (n + ".png"))
            photo.thumbnail((174, 310), Image.Resampling.LANCZOS)
            sheet.paste(photo, (12 + i * 182, 12))
        ImageDraw.Draw(sheet).text((14, 336), locale, fill="#252638")
        sheet.save(build / "contact" / (locale + ".jpg"), quality=91)
        if locale == "ru-RU":
            grid = Image.new("RGB", (4 * 284 + 20, 2 * 496 + 28), "#e1dfdb")
            for i, n in enumerate(NAMES):
                with Image.open(dest / locale / "phone" / (n + ".png")) as photo:
                    photo.thumbnail((274, 488), Image.Resampling.LANCZOS)
                    grid.paste(photo, (15 + (i % 4) * 284, 14 + (i // 4) * 496))
            grid.save(build / "contact" / "ru-RU-grid.jpg", quality=93)


def install(locales, source, build):
    """Validate every requested locale before putting replacement files in place."""
    expected = {n + ".png" for n in NAMES}
    previous = {"1-workout.png", "2-today.png", "3-library.png", "4-home.png"}
    for locale in locales:
        gallery = source / locale / "phone"
        if {p.name for p in gallery.glob("*.png")} != expected:
            raise ValueError(
                f"{locale}: expected exactly the eight gallery files in {gallery}"
            )
        destination = STORE / locale / "phone"
        unexpected = {p.name for p in destination.glob("*.png")} - expected - previous
        if unexpected:
            raise ValueError(
                f"{locale}: additional files in destination: {sorted(unexpected)}"
            )
        for filename in expected:
            path = gallery / filename
            with Image.open(path) as image:
                if (
                    image.format != "PNG"
                    or image.mode != "RGB"
                    or image.size != (1080, 1920)
                ):
                    raise ValueError(f"Unexpected screenshot format: {path}")
                image.verify()
            if path.stat().st_size >= 8 * 1024**2:
                raise ValueError(f"Image exceeds the Play upload limit: {path}")
    upload = build / "upload"
    upload.mkdir(parents=True, exist_ok=True)
    for locale in locales:
        dest = STORE / locale / "phone"
        dest.mkdir(parents=True, exist_ok=True)
        for name in NAMES:
            filename = name + ".png"
            origin = source / locale / "phone" / filename
            shutil.copyfile(origin, dest / filename)
            shutil.copyfile(origin, upload / (locale + "-" + filename))
        for old in previous:
            (dest / old).unlink(missing_ok=True)
    print(
        f"Installed {len(locales) * len(NAMES)} screenshots for {len(locales)} locales."
    )


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("action", choices=["capture", "render", "all", "contact", "install"])
    p.add_argument("locales", nargs="*")
    p.add_argument("--jobs", type=int, default=3)
    p.add_argument("--workdir", type=Path, default=ROOT / "apps/build/play-gallery-v2")
    p.add_argument(
        "--output", type=Path, help="Rendered PNG directory (default: WORKDIR/export)"
    )
    args = p.parse_args()
    output = args.output or args.workdir / "export"
    locales = args.locales or sorted(labels())
    if not set(locales) <= set(labels()):
        p.error("Unknown Play locale")
    if args.action in ("capture", "all"):
        run_capture(locales, args.workdir, args.jobs)
    if args.action in ("render", "all"):
        run_render(locales, args.workdir, args.jobs, output)
    if args.action in ("render", "all", "contact"):
        contact(locales, output, args.workdir)
    if args.action == "install":
        install(locales, output, args.workdir)


if __name__ == "__main__":
    main()
