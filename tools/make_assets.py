#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, blue/pink gradual bridge
arch with rising steps (pink done, blue to do, amber big jump).
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
BLUE = (56, 189, 248)
PINK = (244, 114, 182)
AMBER = (251, 191, 36)
# demo steps: (difficulty, done, big_jump)
STEPS = [(2, True, False), (3, True, False), (4, False, False),
         (5, False, False), (8, False, True)]


def font(size, bold=False):
    p = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
         else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def lerp(a, b, t):
    return tuple(int(a[i] + (b[i] - a[i]) * t) for i in range(3))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (10, 15, 36))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=lerp((10, 15, 36), (24, 16, 52), y / H))
    d.ellipse([-200, -240, 420, 320], fill=BLUE + (48,))
    d.ellipse([840, 430, 1380, 920], fill=PINK + (42,))
    # top pills: brand + language selector
    d.rounded_rectangle([48, 36, 540, 92], 28, fill=(255, 255, 255, 18),
                        outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1124 · Anxiety Plan", font=font(26, True),
           fill=(242, 244, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28,
                            fill=lerp(BLUE, PINK, 0.5) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True),
               fill=(22, 10, 36) if i == 0 else (219, 234, 254))
    d.text((52, 118), "Your gradual bridge", font=font(34, True),
           fill=(242, 244, 255))
    d.text((52, 162), "pink = done · blue = to do · amber = big jump",
           font=font(20), fill=(185, 196, 232))
    # hero glass panel with the bridge
    d.rounded_rectangle([48, 210, 1152, 560], 32, fill=(255, 255, 255, 14),
                        outline=(255, 255, 255, 50), width=2)
    # arch: quadratic bezier (110,500) ctrl (600,190) (1090,500)
    pts = []
    for i in range(101):
        u = i / 100
        x = (1 - u) ** 2 * 110 + 2 * (1 - u) * u * 600 + u ** 2 * 1090
        y = (1 - u) ** 2 * 500 + 2 * (1 - u) * u * 190 + u ** 2 * 500
        pts.append((x, y))
    for i in range(len(pts) - 1):
        d.line([pts[i], pts[i + 1]], fill=lerp(BLUE, PINK, i / len(pts)), width=10)
    d.line([(80, 528), (1120, 528)], fill=BLUE + (140,), width=3)
    n = len(STEPS)
    for i, (diff, done, jump) in enumerate(STEPS):
        u = 0.10 + 0.80 * i / (n - 1)
        x = (1 - u) ** 2 * 110 + 2 * (1 - u) * u * 600 + u ** 2 * 1090
        y = (1 - u) ** 2 * 500 + 2 * (1 - u) * u * 190 + u ** 2 * 500
        grow = min(1.0, max(0.0, t * 1.6 - i * 0.12)) if t > 0 else 1.0
        h = (26 + diff * 13) * (0.25 + 0.75 * grow)
        col = AMBER if jump else (PINK if done else BLUE)
        d.line([(x, 528), (x, y)], fill=(147, 197, 253, 110), width=2)
        d.rounded_rectangle([x - 42, y - h, x + 42, y], 10, fill=col + (235,))
        d.text((x - 10, y - h - 36), str(diff), font=font(28, True),
               fill=(255, 255, 255))
        if jump:
            d.text((x - 34, 238), "⚠ +3", font=font(24, True), fill=AMBER)
    # KPI cards
    cards = [("PROGRESS", "40%"), ("NEXT STEP", "4/10"),
             ("WEEKLY SESSIONS", "5 / 11"), ("WITH SUPPORT", "80%")]
    for i, (lab, val) in enumerate(cards):
        x = 48 + i * 282
        d.rounded_rectangle([x, 588, x + 262, 700], 26,
                            fill=(255, 255, 255, 16), outline=(255, 255, 255, 45))
        d.text((x + 22, 606), lab, font=font(17, True), fill=lerp(BLUE, PINK, i / 3))
        d.text((x + 22, 638), val, font=font(27, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
