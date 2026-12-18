#!/usr/bin/env python3
"""Generate logo.svg, print.png and demo.gif for ARA 1476 (PIL, offline).

The images mirror the dark top-down galactic map UI: deep violet
background, purple accent #c084fc, spiral arms, central bar, Sun marker.
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASSETS = os.path.join(ROOT, "assets")
BG = (13, 7, 22)
CARD = (38, 24, 64)
ACCENT = (192, 132, 252)
TEXT = (243, 232, 255)
MUTED = (184, 166, 217)
SUN = (250, 204, 21)
ARM_COLORS = [(192, 132, 252), (167, 139, 250), (232, 121, 249), (129, 140, 248)]


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
    ]
    for n in names:
        if os.path.exists(n):
            return ImageFont.truetype(n, size)
    return ImageFont.load_default()


def draw_galaxy(draw, cx, cy, scale, rot=0.0, points=True, labels=True, seed=1476):
    rng = random.Random(seed)
    for _ in range(240):
        x = cx + rng.uniform(-16, 16) * scale
        y = cy + rng.uniform(-16, 16) * scale
        r = rng.uniform(0.4, 1.6)
        draw.ellipse([x - r, y - r, x + r, y + r], fill=(233, 213, 255))
    for ring in (4, 8, 12):
        rr = ring * scale
        draw.ellipse([cx - rr, cy - rr, cx + rr, cy + rr],
                     outline=(90, 60, 130), width=1)
    for arm in range(4):
        off = arm * math.pi / 2 + rot
        pts = []
        for i in range(91):
            th = i / 90 * 3.6
            r = 1.6 * math.exp(0.32 * th)
            if r > 15:
                break
            a = off + th
            pts.append((cx + r * math.cos(a) * scale, cy - r * math.sin(a) * scale))
        draw.line(pts, fill=ARM_COLORS[arm], width=max(2, int(scale * 0.55)),
                  joint="curve")
        draw.line(pts, fill=(243, 232, 255), width=1, joint="curve")
    # Central bar (tilted ellipse approximated by a rotated polygon).
    ang = math.radians(-25) + rot
    bar = []
    for i in range(41):
        t = i / 40 * 2 * math.pi
        ex, ey = 2.4 * scale * math.cos(t), 0.75 * scale * math.sin(t)
        bar.append((cx + ex * math.cos(ang) - ey * math.sin(ang),
                    cy + ex * math.sin(ang) + ey * math.cos(ang)))
    draw.polygon(bar, fill=(245, 208, 254))
    draw.ellipse([cx - 4, cy - 4, cx + 4, cy + 4], fill=(255, 255, 255))
    if points:
        # Sun at (0, -8.2) kpc -> below centre, rotating with the disc.
        sx = cx + 8.2 * scale * math.sin(rot)
        sy = cy + 8.2 * scale * math.cos(rot)
        draw.ellipse([sx - 15, sy - 15, sx + 15, sy + 15], outline=SUN, width=2)
        draw.ellipse([sx - 6, sy - 6, sx + 6, sy + 6], fill=SUN)
        if labels:
            draw.text((sx + 18, sy - 8), "Sun · R0 8.2 kpc", fill=(253, 230, 138),
                      font=font(15, bold=True))
        demo = [("Orion Nebula", -0.19, -8.55), ("Cygnus X", 1.38, -7.96),
                ("Perseus arm point", 1.41, -9.61), ("Norma arm point", 1.71, -3.50),
                ("Outer fringe point", 0, -14.2)]
        for name, x, y in demo:
            px, py = cx + x * scale, cy - y * scale
            draw.ellipse([px - 5, py - 5, px + 5, py + 5], fill=(255, 255, 255),
                         outline=ACCENT, width=2)
            if labels:
                draw.text((px + 9, py - 7), name, fill=(233, 213, 255), font=font(13))


def make_logo():
    svg = ['<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">',
           '<rect width="240" height="240" rx="48" fill="#0d0716"/>']
    cx = cy = 120.0
    scale = 6.8
    colors = ["#c084fc", "#a78bfa", "#e879f9", "#818cf8"]
    for arm in range(4):
        off = arm * math.pi / 2
        pts = []
        for i in range(61):
            th = i / 60 * 3.6
            r = 1.6 * math.exp(0.32 * th)
            if r > 15:
                break
            a = off + th
            pts.append(f"{cx + r * math.cos(a) * scale:.1f},{cy - r * math.sin(a) * scale:.1f}")
        svg.append(f'<polyline points="{" ".join(pts)}" fill="none" stroke="{colors[arm]}" '
                   f'stroke-width="7" stroke-linecap="round" stroke-opacity="0.85"/>')
    svg.append(f'<ellipse cx="{cx}" cy="{cy}" rx="{2.4*scale:.1f}" ry="{0.75*scale:.1f}" '
               f'fill="#f5d0fe" transform="rotate(-25 {cx} {cy})"/>')
    sx, sy = cx, cy + 8.2 * scale
    svg.append(f'<circle cx="{sx:.1f}" cy="{sy:.1f}" r="13" fill="#facc15" fill-opacity="0.25"/>')
    svg.append(f'<circle cx="{sx:.1f}" cy="{sy:.1f}" r="6" fill="#facc15"/>')
    svg.append("</svg>")
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write("\n".join(svg) + "\n")


def make_print():
    img = Image.new("RGB", (1200, 675), BG)
    d = ImageDraw.Draw(img, "RGBA")
    d.rounded_rectangle([36, 30, 1164, 645], radius=26, fill=CARD + (140,),
                        outline=ACCENT + (90,), width=1)
    d.text((64, 52), "ARA 1476 · Milky Way Mapper", fill=TEXT, font=font(34, bold=True))
    d.text((64, 98), "Our galaxy seen from above — arms, bar and the Sun's place in it.",
           fill=MUTED, font=font(17))
    for i, lang in enumerate(["EN", "PT", "ES"]):
        x = 1000 + i * 56
        fill = ACCENT if i == 0 else (30, 18, 52)
        d.rounded_rectangle([x, 52, x + 48, 88], radius=18, fill=fill)
        d.text((x + 12, 60), lang, fill=(28, 11, 51) if i == 0 else MUTED,
               font=font(16, bold=True))
    draw_galaxy(d, 330, 390, 15.5)
    stats = [("8.2", "kpc Sun → centre"), ("220", "km/s flat rotation"),
             ("230", "Myr per solar orbit"), ("8", "points on the map")]
    for i, (v, k) in enumerate(stats):
        x = 640 + (i % 2) * 250
        y = 170 + (i // 2) * 118
        d.rounded_rectangle([x, y, x + 230, y + 100], radius=18, fill=(30, 18, 52, 200),
                            outline=ACCENT + (80,))
        d.text((x + 18, y + 14), v, fill=ACCENT, font=font(38, bold=True))
        d.text((x + 18, y + 62), k, fill=MUTED, font=font(14))
    rows = [("Sagittarius A*", "R 0.00", "Central bar"),
            ("Norma arm point", "R 3.90", "Norma arm"),
            ("Sun", "R 8.20", "Orion spur"),
            ("Perseus arm point", "R 9.72", "Perseus arm"),
            ("Outer fringe point", "R 14.20", "Outer arm")]
    y = 428
    for name, r, arm in rows:
        d.text((640, y), name, fill=TEXT, font=font(16))
        d.text((880, y), r, fill=MUTED, font=font(16))
        d.text((980, y), arm, fill=ACCENT, font=font(16, bold=True))
        y += 34
    d.text((64, 612), "127.0.0.1:14760 · local only · EN / PT / ES",
           fill=MUTED, font=font(14))
    img.save(os.path.join(ASSETS, "print.png"))


def make_gif():
    frames = []
    for f in range(24):
        img = Image.new("RGB", (720, 540), BG)
        d = ImageDraw.Draw(img, "RGBA")
        d.text((28, 22), "ARA 1476 · Milky Way Mapper", fill=TEXT, font=font(24, bold=True))
        d.text((28, 56), "Top-down galactic map · Sun at R0 = 8.2 kpc",
               fill=MUTED, font=font(15))
        rot = f / 24 * 0.9
        draw_galaxy(d, 360, 310, 13.0, rot=rot, labels=False)
        # Fixed demo points fade in over the first half.
        if f >= 6:
            d.text((28, 500), "Perseus · Sagittarius · Norma · Orion spur",
                   fill=ACCENT, font=font(16, bold=True))
        frames.append(img)
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)


if __name__ == "__main__":
    os.makedirs(ASSETS, exist_ok=True)
    make_logo()
    make_print()
    make_gif()
    print("wrote assets/logo.svg assets/print.png assets/demo.gif")
