#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark coral counter diagnosis — striped awning,
shelves, counter, queue dots, shop chips and dimension bars.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CORAL = (255, 107, 87)
PEACH = (255, 177, 153)
CREAM = (255, 228, 218)
ROSE = (225, 29, 72)
TEAL = (45, 212, 191)


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    p = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (26, 11, 14))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(26 + int(14 * y / H), 11 + int(6 * y / H), 14 + int(10 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=CORAL + (52,))
    d.ellipse([840, 430, 1380, 920], fill=ROSE + (42,))
    # top bar + language pills
    d.rounded_rectangle([48, 34, 600, 90], 28, fill=(255, 255, 255, 18), outline=PEACH + (90,))
    d.text((72, 48), "ARA 1296 · Small Shop Consultant", font=font(25, True), fill=(255, 241, 236))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28, fill=CORAL if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 50), lab, font=font(20, True), fill=(43, 10, 6) if i == 0 else CREAM)
    # shop chips
    shops = [("Papelaria Central", "46.3", True), ("Atelier Flor", "53.5", False),
             ("Loja do Porto", "64.6", False), ("Mercado Bairro", "74.0", False),
             ("Corner Bakery", "94.4", False)]
    x = 48
    for name, score, on in shops:
        w = 34 + int(d.textlength(name + " " + score, font=font(19, True)))
        if x + w > 1152:
            break
        d.rounded_rectangle([x, 112, x + w, 158], 23,
                            fill=ROSE if on else (255, 255, 255, 16),
                            outline=None if on else PEACH + (90,))
        d.text((x + 17, 123), name + " " + score, font=font(19, True), fill=(255, 255, 255) if on else CREAM)
        x += w + 12
    # left card: counter diagnosis
    d.rounded_rectangle([48, 182, 700, 700], 32, fill=(255, 255, 255, 15), outline=PEACH + (80,), width=2)
    d.text((76, 204), "Counter diagnosis", font=font(28, True), fill=(255, 241, 236))
    # awning stripes
    ax0, ay0, ax1, ay1 = 76, 252, 672, 306
    stripe = 54
    for i in range(int((ax1 - ax0) / stripe) + 1):
        col = CORAL if i % 2 == 0 else CREAM
        d.rectangle([ax0 + i * stripe, ay0, min(ax1, ax0 + (i + 1) * stripe), ay1], fill=col)
        cx = ax0 + i * stripe + stripe / 2
        if cx + stripe / 2 <= ax1 + 1:
            d.pieslice([cx - stripe / 2, ay1 - 24, cx + stripe / 2, ay1 + 24], 0, 180, fill=col)
    # window + shelves
    d.rounded_rectangle([76, 336, 672, 500], 18, fill=(255, 138, 117, 26), outline=(255, 255, 255, 60), width=2)
    for i in range(5):
        sx = 104 + i * 112
        d.rounded_rectangle([sx, 372, sx + 84, 452], 12, fill=(255, 255, 255, 22))
        d.rectangle([sx, 440, sx + 84, 452], fill=(255, 138, 117))
        for j, col in enumerate([CORAL, PEACH, ROSE]):
            bx = sx + 12 + j * 24
            bh = 26 + ((i * 7 + j * 13) % 30)
            d.rounded_rectangle([bx, 440 - bh, bx + 17, 440], 4, fill=col)
    # counter bar + queue dots (bobbing with t)
    d.rounded_rectangle([76, 512, 672, 538], 12, fill=(150, 66, 20))
    for i in range(3):
        cx = 120 + i * 64
        cy = 578 + int(7 * math.sin(t * 6.28 + i * 1.1))
        d.ellipse([cx - 17, cy - 17, cx + 17, cy + 17], fill=CORAL, outline=PEACH, width=3)
    d.text((310, 552), "46.3", font=font(60, True), fill=PEACH)
    d.text((492, 588), "/100 strained", font=font(21, True), fill=CORAL)
    d.text((76, 632), "Weakest area: Stock · operating margin -15.1%", font=font(21), fill=CREAM)
    # right card: dimension bars + KPI
    d.rounded_rectangle([724, 182, 1152, 700], 32, fill=(255, 255, 255, 15), outline=PEACH + (80,), width=2)
    d.text((752, 204), "Area scores", font=font(28, True), fill=(255, 241, 236))
    dims = [("Sales funnel", 34.0), ("Gross margin", 82.5), ("Fixed costs", 34.0),
            ("Stock", 9.0), ("Checkout service", 85.0), ("Loyalty", 33.3)]
    for i, (lab, v) in enumerate(dims):
        y = 262 + i * 58
        d.text((752, y), lab, font=font(20), fill=CREAM)
        d.rounded_rectangle([752, y + 28, 1052, y + 44], 8, fill=(255, 255, 255, 28))
        grow = 0.75 + 0.25 * t
        col = ROSE if v < 40 else (CORAL if v < 60 else TEAL)
        d.rounded_rectangle([752, y + 28, 752 + 300 * v / 100 * grow, y + 44], 8, fill=col)
        d.text((1066, y + 22), f"{v:.1f}", font=font(21, True), fill=(255, 255, 255))
    d.rounded_rectangle([752, 620, 1124, 676], 20, fill=(255, 255, 255, 16), outline=PEACH + (70,))
    d.text((776, 636), "11 bottlenecks · gain/mo 6462", font=font(21, True), fill=TEAL)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
