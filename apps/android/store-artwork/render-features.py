#!/usr/bin/env python3
"""Render Play feature graphics. Run with Pillow, Python Playwright and Chrome on macOS.

    python3 apps/android/store-artwork/render-features.py
    python3 apps/android/store-artwork/render-features.py en-US ru-RU

The full run also creates a contact sheet under apps/build/play-gallery-v2/.
"""
import argparse
import base64
from html import escape
from io import BytesIO
import json
from pathlib import Path

from PIL import Image, ImageDraw
from playwright.sync_api import sync_playwright

HERE = Path(__file__).resolve().parent
PLAY = HERE.parent / 'play'
ROOT = HERE.parents[2]
PREVIEWS = ROOT / 'apps/build/play-gallery-v2'
SIZE = (1024, 500)
LANG = {'iw-IL': 'he-IL', 'no-NO': 'nb-NO'}
RTL = {'ar', 'fa', 'iw-IL'}


def uri(path, mime):
    return 'data:' + mime + ';base64,' + base64.b64encode(path.read_bytes()).decode('ascii')


CSS = '''
* { box-sizing: border-box; }
html, body { margin: 0; padding: 0; width: 1024px; height: 500px; }
main { width: 1024px; height: 500px; position: relative; overflow: hidden; background: #fff; color: #172333; }
.figure { position: absolute; top: 1px; right: 2px; width: 498px; height: 498px; object-fit: contain; mix-blend-mode: multiply; }
.brand { position: absolute; inset: 88px auto auto 58px; height: 48px; display: flex; align-items: center; gap: 11px; font: 700 37px/1 -apple-system, BlinkMacSystemFont, 'Arial', sans-serif; letter-spacing: -2.1px; color: #142031; }
.brand img { display: block; width: 47px; height: 47px; }
h1 { position: absolute; top: 172px; left: 56px; width: 484px; margin: 0; font: 560 76px/1.02 'STIX Two Text', Georgia, serif; letter-spacing: -.043em; }
h1 span { display: block; width: max-content; max-width: none; white-space: nowrap; }
h1[dir=rtl] { display: flex; flex-direction: column; align-items: flex-start; left: 55px; width: 445px; letter-spacing: 0; line-height: 1.27; }
:lang(ar) h1, :lang(fa) h1 { font-family: 'Geeza Pro','Times New Roman',serif; }
:lang(he) h1 { font-family: 'Times New Roman', 'Arial Hebrew', serif; }
:lang(ja) h1 { font-family: 'Hiragino Mincho ProN', serif; }
:lang(ko) h1 { font-family: 'AppleMyungjo', serif; }
:lang(zh-CN) h1 { font-family: 'Songti SC', serif; }
:lang(zh-TW) h1 { font-family: 'Songti TC', serif; }
:lang(th) h1 { font-family: 'Thonburi', sans-serif; }
:lang(ja) h1, :lang(ko) h1, :lang(zh) h1, :lang(th) h1 { line-height: 1.24; letter-spacing: -.04em; }
'''


def render(page, locale, lines, figure, icon):
    lang = LANG.get(locale, locale)
    direction = 'rtl' if locale in RTL else 'ltr'
    headline = ''.join(f'<span>{escape(line)}</span>' for line in lines)
    page.set_content(f'''<!doctype html><html lang="{escape(lang)}"><meta charset="utf-8"><style>{CSS}</style>
        <main><img class="figure" alt="" src="{figure}">
        <div class="brand" dir="ltr"><img alt="" src="{icon}">morning30</div>
        <h1 dir="{direction}">{headline}</h1></main></html>''', wait_until='load')
    metrics = page.evaluate('''async () => {
      await document.fonts.ready;
      const title = document.querySelector('h1');
      const lines = [...title.children];
      let size = parseInt(getComputedStyle(title).fontSize);
      while (lines.some(line => line.getBoundingClientRect().width > title.clientWidth - 3) && size > 42) {
        title.style.fontSize = --size + 'px';
      }
      return {size, left: Math.min(...lines.map(line => line.getBoundingClientRect().left)),
        right: Math.max(...lines.map(line => line.getBoundingClientRect().right)), bottom: title.getBoundingClientRect().bottom,
        artReady: [...document.images].every(img => img.complete && img.naturalWidth > 0)};
    }''')
    if not (metrics['artReady'] and metrics['left'] >= 48 and metrics['right'] <= 549 and metrics['bottom'] <= 451):
        raise ValueError(f'{locale}: invalid title or unloaded artwork: {metrics}')
    dest = PLAY / locale / 'feature.png'
    with Image.open(BytesIO(page.screenshot(type='png', animations='disabled'))) as image:
        assert image.size == SIZE
        image.convert('RGB').save(dest, format='PNG', optimize=True)
    return dest


def contact_sheet(paths, dest, columns, width):
    h = round(width * SIZE[1] / SIZE[0])
    pad, caption = 10, 22
    rows = (len(paths) + columns - 1) // columns
    sheet = Image.new('RGB', (columns * (width + pad) + pad, rows * (h + pad + caption) + pad), '#ebe8e2')
    draw = ImageDraw.Draw(sheet)
    for i, path in enumerate(paths):
        x, y = pad + (i % columns)*(width + pad), pad + (i // columns)*(h + pad + caption)
        with Image.open(path) as image:
            sheet.paste(image.resize((width,h),Image.Resampling.LANCZOS),(x,y))
        draw.text((x,y+h+3), path.parent.name, fill='#172333')
    sheet.save(dest, quality=93, subsampling=0)


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument('locales', nargs='*')
    chosen = args.parse_args().locales
    titles = json.loads((HERE/'feature-titles.json').read_text())
    assert set(titles) == {path.parent.name for path in PLAY.glob('*/listing.md')}
    # Original exercise illustration used on the first Play feature graphic.
    figure = uri(ROOT/'assets/static/exercise-art/v1/BL03/f/still.webp', 'image/webp')
    icon = uri(ROOT/'assets/static/icon.svg', 'image/svg+xml')
    with sync_playwright() as driver:
        browser = driver.chromium.launch(channel='chrome')
        page = browser.new_page(viewport={'width':SIZE[0], 'height':SIZE[1]}, device_scale_factor=1)
        paths = [render(page, code, titles[code], figure, icon) for code in chosen or titles]
        browser.close()
    PREVIEWS.mkdir(parents=True, exist_ok=True)
    if not chosen:
        contact_sheet(paths, PREVIEWS/'feature-all.jpg', columns=4, width=320)
        contact_sheet([PLAY/c/'feature.png' for c in ['en-US','ru-RU','ar','iw-IL','ja-JP','th','zh-TW','ko-KR']], PREVIEWS/'feature-sample.jpg', columns=2, width=512)
    print(f'{len(paths)} RGB feature graphics rendered at {SIZE[0]}×{SIZE[1]}')


if __name__ == '__main__':
    main()
