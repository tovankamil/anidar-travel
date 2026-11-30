import math
import os
import subprocess
from PIL import Image, ImageDraw, ImageEnhance, ImageFilter, ImageFont

WIDTH, HEIGHT = 1280, 720
FPS = 30
DURATION = 15.0
TOTAL_FRAMES = int(FPS * DURATION)

ROOT_DIR = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
BG_IMAGE_PATH = os.path.join(ROOT_DIR, "anidar-frontend", "public", "images", "packages", "umroh-vip-ramadhan.jpg")
AUDIO_HARAM_PATH = os.path.join(ROOT_DIR, "anidar-frontend", "public", "audio", "masjidil-haram.mp3")
AUDIO_TALBIYAH_PATH = os.path.join(ROOT_DIR, "anidar-frontend", "public", "audio", "talbiyah.mp3")
OUT_VIDEO_PATH = os.path.join(ROOT_DIR, "anidar-frontend", "public", "videos", "promo-vip-ramadhan.mp4")

FONT_BOLD = "C:/Windows/Fonts/segoeuib.ttf"
FONT_REG = "C:/Windows/Fonts/segoeui.ttf"
if not os.path.exists(FONT_BOLD):
    FONT_BOLD = "C:/Windows/Fonts/arialbd.ttf"
if not os.path.exists(FONT_REG):
    FONT_REG = "C:/Windows/Fonts/arial.ttf"


def ease_out_cubic(x: float) -> float:
    x = max(0.0, min(1.0, x))
    return 1.0 - (1.0 - x) ** 3


def clamp01(x: float) -> float:
    return max(0.0, min(1.0, x))


def load_font(path: str, size: int) -> ImageFont.FreeTypeFont:
    try:
        return ImageFont.truetype(path, size)
    except Exception:
        return ImageFont.load_default()


def draw_rounded_box(draw: ImageDraw.ImageDraw, xy, radius, fill, outline=None, width=1):
    draw.rounded_rectangle(xy, radius=radius, fill=fill, outline=outline, width=width)


def draw_centered_text(draw: ImageDraw.ImageDraw, y: float, text: str, font, fill):
    bbox = draw.textbbox((0, 0), text, font=font)
    tw = bbox[2] - bbox[0]
    x = (WIDTH - tw) / 2
    draw.text((x, y), text, font=font, fill=fill)


def main():
    os.makedirs(os.path.dirname(OUT_VIDEO_PATH), exist_ok=True)
    base_bg = Image.open(BG_IMAGE_PATH).convert("RGBA")

    f_badge = load_font(FONT_BOLD, 20)
    f_title = load_font(FONT_BOLD, 64)
    f_sub = load_font(FONT_BOLD, 30)
    f_card_title = load_font(FONT_BOLD, 24)
    f_card_body = load_font(FONT_REG, 21)
    f_price = load_font(FONT_BOLD, 74)
    f_cta = load_font(FONT_BOLD, 32)
    f_small = load_font(FONT_REG, 20)

    # Pre-build dark gradient overlay for contrast
    overlay_grad = Image.new("RGBA", (WIDTH, HEIGHT), (15, 13, 10, 145))

    ffmpeg_cmd = [
        "ffmpeg",
        "-y",
        "-f", "rawvideo",
        "-vcodec", "rawvideo",
        "-pix_fmt", "rgba",
        "-s", f"{WIDTH}x{HEIGHT}",
        "-r", str(FPS),
        "-i", "-",
        "-f", "lavfi",
        "-i", "aevalsrc='0.18*sin(2*PI*146.83*t)+0.14*sin(2*PI*220.00*t)+0.10*sin(2*PI*293.66*t)+0.08*sin(2*PI*369.99*t)':s=44100:d=15",
        "-filter_complex",
        "[1:a]lowpass=f=650,volume=0.32,afade=t=in:st=0:d=1.5,afade=t=out:st=13.0:d=2.0[aout]",
        "-map", "0:v",
        "-map", "[aout]",
        "-c:v", "libx264",
        "-pix_fmt", "yuv420p",
        "-preset", "medium",
        "-crf", "20",
        "-movflags", "+faststart",
        "-c:a", "aac",
        "-b:a", "128k",
        "-t", str(DURATION),
        OUT_VIDEO_PATH,
    ]

    proc = subprocess.Popen(ffmpeg_cmd, stdin=subprocess.PIPE, stderr=subprocess.PIPE)

    for frame_idx in range(TOTAL_FRAMES):
        t = frame_idx / FPS

        # Deterministic Ken Burns zoom (1.0 -> 1.14)
        zoom = 1.0 + 0.14 * (t / DURATION)
        crop_w = int(base_bg.width / zoom)
        crop_h = int(crop_w * HEIGHT / WIDTH)
        if crop_h > base_bg.height:
            crop_h = base_bg.height
            crop_w = int(crop_h * WIDTH / HEIGHT)
        cx = (base_bg.width - crop_w) // 2
        cy = int((base_bg.height - crop_h) * (0.42 + 0.08 * math.sin(t * 0.25)))
        bg_crop = base_bg.crop((cx, cy, cx + crop_w, cy + crop_h)).resize((WIDTH, HEIGHT), Image.Resampling.LANCZOS)

        frame = Image.alpha_composite(bg_crop, overlay_grad)
        layer = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
        draw = ImageDraw.Draw(layer)

        # Deterministic golden floating particles
        for i in range(18):
            px = int((i * 173 + t * (18 + (i % 5) * 6)) % WIDTH)
            py = int((HEIGHT - ((i * 97 + t * (28 + (i % 4) * 9)) % HEIGHT)))
            r = 2 + (i % 3)
            alpha = int(60 + 45 * math.sin(t * 2.0 + i))
            draw.ellipse((px - r, py - r, px + r, py + r), fill=(253, 232, 150, alpha))

        # Top subtle brand bar (always visible after 0.2s)
        top_alpha = int(255 * ease_out_cubic(t / 0.5))
        draw_rounded_box(
            draw,
            (48, 34, 340, 78),
            radius=22,
            fill=(42, 38, 30, int(210 * (top_alpha / 255))),
            outline=(253, 232, 150, int(180 * (top_alpha / 255))),
            width=1,
        )
        draw.text((70, 44), "ANIDAR TRAVEL • SYARIAH", font=f_badge, fill=(253, 232, 150, top_alpha))

        # SCENE 1: 0.0s - 3.8s (Hook & Title)
        if t < 3.8:
            fade_in = ease_out_cubic(t / 0.7)
            fade_out = 1.0 - ease_out_cubic((t - 3.2) / 0.6) if t > 3.2 else 1.0
            a = int(255 * clamp01(fade_in * fade_out))
            dy = int(32 * (1.0 - fade_in))

            draw_rounded_box(
                draw,
                (440, 185 + dy, 840, 228 + dy),
                radius=21,
                fill=(253, 232, 150, a),
            )
            draw_centered_text(draw, 194 + dy, "PAKET EKSKLUSIF 2026", f_badge, (42, 38, 30, a))
            draw_centered_text(draw, 252 + dy, "UMROH VIP RAMADHAN", f_title, (255, 255, 255, a))
            draw_centered_text(draw, 338 + dy, "Lailatul Qadar 16 Hari • Hotel Bintang 5 Pelataran Haram", f_sub, (253, 232, 150, a))

        # SCENE 2: 3.6s - 8.4s (Hotel, Airline & Schedule Cards)
        if 3.6 <= t < 8.4:
            local_t = t - 3.6
            fade_out = 1.0 - ease_out_cubic((t - 7.8) / 0.6) if t > 7.8 else 1.0
            a_head = int(255 * clamp01(ease_out_cubic(local_t / 0.5) * fade_out))
            draw_centered_text(draw, 112, "FASILITAS & JADWAL KEBERANGKATAN", f_sub, (253, 232, 150, a_head))

            cards = [
                ("KEBERANGKATAN & KUOTA", "20 September 2026  •  16 Hari  •  30 Kursi"),
                ("MASKAPAI PENERBANGAN", "Garuda Indonesia (Direct Flight)"),
                ("HOTEL MAKKAH (BINTANG 5)", "Swissotel Al Maqam Makkah — Depan Pelataran"),
                ("HOTEL MADINAH (BINTANG 5)", "The Oberoi Madinah — Dekat Masjid Nabawi"),
            ]
            for idx, (c_title, c_val) in enumerate(cards):
                c_prog = ease_out_cubic((local_t - idx * 0.25) / 0.55)
                ca = int(255 * clamp01(c_prog * fade_out))
                if ca <= 0:
                    continue
                y0 = 180 + idx * 112 + int(24 * (1.0 - c_prog))
                draw_rounded_box(
                    draw,
                    (190, y0, 1090, y0 + 92),
                    radius=22,
                    fill=(251, 249, 244, int(235 * (ca / 255))),
                    outline=(253, 232, 150, ca),
                    width=2,
                )
                draw.text((226, y0 + 16), c_title, font=f_badge, fill=(138, 97, 0, ca))
                draw.text((226, y0 + 46), c_val, font=f_card_title, fill=(42, 38, 30, ca))

        # SCENE 3: 8.2s - 12.0s (Price & DP)
        if 8.2 <= t < 12.0:
            local_t = t - 8.2
            fade_in = ease_out_cubic(local_t / 0.6)
            fade_out = 1.0 - ease_out_cubic((t - 11.4) / 0.6) if t > 11.4 else 1.0
            a = int(255 * clamp01(fade_in * fade_out))
            dy = int(28 * (1.0 - fade_in))

            draw_rounded_box(
                draw,
                (170, 165 + dy, 1110, 545 + dy),
                radius=34,
                fill=(42, 38, 30, int(230 * (a / 255))),
                outline=(253, 232, 150, a),
                width=3,
            )
            draw_centered_text(draw, 205 + dy, "INVESTASI IBADAH VIP RAMADHAN", f_sub, (239, 236, 227, a))
            draw_centered_text(draw, 265 + dy, "Rp 45.000.000", f_price, (253, 232, 150, a))
            draw_rounded_box(
                draw,
                (390, 380 + dy, 890, 434 + dy),
                radius=27,
                fill=(15, 107, 70, a),
            )
            draw_centered_text(draw, 392 + dy, "DP RINGAN MULAI Rp 1.000.000", f_card_title, (255, 255, 255, a))
            draw_centered_text(
                draw,
                465 + dy,
                "Pembayaran Hybrid: BSI VA • QRIS Dinamis • Tabungan Umroh",
                f_card_body,
                (239, 236, 227, a),
            )

        # SCENE 4: 11.8s - 15.0s (CTA & Hold)
        if t >= 11.8:
            local_t = t - 11.8
            fade_in = ease_out_cubic(local_t / 0.6)
            a = int(255 * clamp01(fade_in))
            dy = int(24 * (1.0 - fade_in))

            draw_centered_text(draw, 195 + dy, "AMANKAN KURSI RAMADHAN ANDA", f_title, (255, 255, 255, a))
            draw_centered_text(draw, 285 + dy, "Kuota Terbatas Hanya 30 Jamaah", f_sub, (253, 232, 150, a))

            draw_rounded_box(
                draw,
                (310, 355 + dy, 970, 435 + dy),
                radius=40,
                fill=(253, 232, 150, a),
            )
            draw_centered_text(draw, 376 + dy, "anidar.tofan.my.id", f_cta, (42, 38, 30, a))

            draw_rounded_box(
                draw,
                (370, 465 + dy, 910, 520 + dy),
                radius=27,
                fill=(15, 107, 70, a),
            )
            draw_centered_text(draw, 478 + dy, "WhatsApp Resmi: 0822-9230-1999", f_card_title, (255, 255, 255, a))

        frame = Image.alpha_composite(frame, layer)
        proc.stdin.write(frame.tobytes())

    proc.stdin.close()
    stderr_out = proc.stderr.read().decode("utf-8", errors="ignore")
    ret = proc.wait()
    if ret != 0:
        raise RuntimeError(f"ffmpeg failed ({ret}):\n{stderr_out}")
    print(f"SUCCESS: Rendered {OUT_VIDEO_PATH} ({os.path.getsize(OUT_VIDEO_PATH)} bytes)")


if __name__ == "__main__":
    main()
