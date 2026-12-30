#!/usr/bin/env python3
"""Generate multi-resolution app icons for PKP Generator."""

from pathlib import Path
from PIL import Image, ImageDraw, ImageFilter

ROOT = Path(__file__).resolve().parent.parent
ASSETS_DIR = ROOT / "assets"
STATIC_DIR = ROOT / "web" / "static"


def lerp(a: float, b: float, t: float) -> int:
    return int(round(a + (b - a) * t))


def make_gradient(size: int) -> Image.Image:
    """Create diagonal navy -> royal blue gradient matching #0f172a -> #1e3a8a -> #1d4ed8."""
    stops = [
        (0.0, (15, 23, 42)),     # #0f172a
        (0.55, (30, 58, 138)),   # #1e3a8a
        (1.0, (29, 78, 216)),    # #1d4ed8
    ]
    grad = Image.new("RGBA", (size, size))
    px = grad.load()
    denom = float(max(1, 2 * (size - 1)))
    for y in range(size):
        for x in range(size):
            t = (x + y) / denom
            if t <= stops[1][0]:
                lt = (t - stops[0][0]) / (stops[1][0] - stops[0][0])
                c0, c1 = stops[0][1], stops[1][1]
            else:
                lt = (t - stops[1][0]) / (stops[2][0] - stops[1][0])
                c0, c1 = stops[1][1], stops[2][1]
            px[x, y] = (
                lerp(c0[0], c1[0], lt),
                lerp(c0[1], c1[1], lt),
                lerp(c0[2], c1[2], lt),
                255,
            )
    return grad


def render_icon(size: int = 1024) -> Image.Image:
    canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))

    # Squircle badge bounds
    pad = int(size * 0.05)
    box = [pad, pad, size - pad, size - pad]
    radius = int(size * 0.22)

    # Outer soft shadow
    shadow = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    sd = ImageDraw.Draw(shadow)
    sd.rounded_rectangle(
        [pad, pad + int(size * 0.015), size - pad, size - pad + int(size * 0.015)],
        radius=radius,
        fill=(10, 18, 38, 110),
    )
    shadow = shadow.filter(ImageFilter.GaussianBlur(radius=int(size * 0.02)))
    canvas.alpha_composite(shadow)

    # Gradient squircle background
    grad = make_gradient(size)
    mask = Image.new("L", (size, size), 0)
    md = ImageDraw.Draw(mask)
    md.rounded_rectangle(box, radius=radius, fill=255)
    badge = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    badge.paste(grad, (0, 0), mask)

    # Subtle top sheen highlight
    sheen = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    shd = ImageDraw.Draw(sheen)
    shd.ellipse(
        [int(size * 0.05), -int(size * 0.22), int(size * 0.95), int(size * 0.56)],
        fill=(255, 255, 255, 28),
    )
    sheen_masked = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    sheen_masked.paste(sheen, (0, 0), mask)
    badge.alpha_composite(sheen_masked)

    # Gold border frame accent (#f59e0b)
    bd = ImageDraw.Draw(badge)
    border_w = max(4, int(size * 0.026))
    bd.rounded_rectangle(
        [pad + border_w // 2, pad + border_w // 2, size - pad - border_w // 2, size - pad - border_w // 2],
        radius=radius - border_w // 2,
        outline=(245, 158, 11, 235),
        width=border_w,
    )
    canvas.alpha_composite(badge)

    # Document sheet shadow
    doc_l = int(size * 0.24)
    doc_t = int(size * 0.17)
    doc_r = int(size * 0.72)
    doc_b = int(size * 0.80)
    doc_rad = int(size * 0.05)

    doc_shadow = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    dsd = ImageDraw.Draw(doc_shadow)
    dsd.rounded_rectangle(
        [doc_l + int(size * 0.015), doc_t + int(size * 0.022), doc_r + int(size * 0.015), doc_b + int(size * 0.022)],
        radius=doc_rad,
        fill=(8, 15, 35, 130),
    )
    doc_shadow = doc_shadow.filter(ImageFilter.GaussianBlur(radius=int(size * 0.018)))
    canvas.alpha_composite(doc_shadow)

    # White document sheet
    doc = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    dd = ImageDraw.Draw(doc)
    dd.rounded_rectangle([doc_l, doc_t, doc_r, doc_b], radius=doc_rad, fill=(255, 255, 255, 255))

    # Gold header strip clipped to document top (preserve opaque white body below header)
    doc_mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(doc_mask).rounded_rectangle([doc_l, doc_t, doc_r, doc_b], radius=doc_rad, fill=255)
    hdr = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    hd = ImageDraw.Draw(hdr)
    hdr_h = int(size * 0.115)
    hd.rectangle([doc_l, doc_t, doc_r, doc_t + hdr_h], fill=(245, 158, 11, 255))
    # Subtle darker amber bottom line on header
    hd.rectangle([doc_l, doc_t + hdr_h - int(size * 0.014), doc_r, doc_t + hdr_h], fill=(217, 119, 6, 255))
    hdr_clipped = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    hdr_clipped.paste(hdr, (0, 0), doc_mask)
    doc.alpha_composite(hdr_clipped)

    # Small white accent bar inside header representing title
    dd = ImageDraw.Draw(doc)
    dd.rounded_rectangle(
        [doc_l + int(size * 0.055), doc_t + int(size * 0.036), doc_r - int(size * 0.14), doc_t + int(size * 0.068)],
        radius=int(size * 0.016),
        fill=(255, 251, 235, 240),
    )

    # Report lines + mini grid rows
    line_l = doc_l + int(size * 0.055)
    line_r = doc_r - int(size * 0.055)
    bar_colors = [
        (30, 58, 138, 235),   # dark blue lead row
        (100, 116, 139, 210), # slate row
        (100, 116, 139, 210), # slate row
        (148, 163, 184, 215), # lighter row
        (148, 163, 184, 215), # lighter row
    ]
    bar_widths = [0.78, 1.0, 0.90, 0.72, 0.56]
    start_y = doc_t + hdr_h + int(size * 0.075)
    gap_y = int(size * 0.078)
    bar_h = int(size * 0.036)

    for i, (color, wf) in enumerate(zip(bar_colors, bar_widths)):
        y0 = start_y + i * gap_y
        x1 = line_l + int((line_r - line_l) * wf)
        # Small leading bullet square on rows 1..3
        if i >= 1:
            sq = bar_h
            sq_color = (29, 78, 216, 220) if i == 1 else (16, 185, 129, 220) if i == 2 else (203, 213, 225, 255)
            dd.rounded_rectangle([line_l, y0, line_l + sq, y0 + sq], radius=int(size * 0.01), fill=sq_color)
            bx0 = line_l + sq + int(size * 0.025)
            if x1 > bx0 + int(size * 0.04):
                dd.rounded_rectangle([bx0, y0, x1, y0 + bar_h], radius=int(size * 0.016), fill=color)
        else:
            dd.rounded_rectangle([line_l, y0, x1, y0 + bar_h], radius=int(size * 0.016), fill=color)

    canvas.alpha_composite(doc)

    # Emerald check badge (#10b981) bottom-right
    cx = int(size * 0.69)
    cy = int(size * 0.70)
    cr = int(size * 0.19)

    badge_shadow = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    bsd = ImageDraw.Draw(badge_shadow)
    bsd.ellipse(
        [cx - cr, cy - cr + int(size * 0.018), cx + cr, cy + cr + int(size * 0.018)],
        fill=(6, 40, 32, 130),
    )
    badge_shadow = badge_shadow.filter(ImageFilter.GaussianBlur(radius=int(size * 0.018)))
    canvas.alpha_composite(badge_shadow)

    chk_layer = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    cd = ImageDraw.Draw(chk_layer)
    # White protective ring
    ring_w = int(size * 0.026)
    cd.ellipse([cx - cr - ring_w, cy - cr - ring_w, cx + cr + ring_w, cy + cr + ring_w], fill=(255, 255, 255, 255))
    # Emerald circle
    cd.ellipse([cx - cr, cy - cr, cx + cr, cy + cr], fill=(16, 185, 129, 255))
    # Subtle darker emerald inner ring for crispness at small sizes
    cd.ellipse([cx - cr, cy - cr, cx + cr, cy + cr], outline=(5, 150, 105, 255), width=max(3, int(size * 0.012)))

    # Bold crisp checkmark stroke
    p1 = (cx - int(cr * 0.42), cy + int(cr * 0.02))
    p2 = (cx - int(cr * 0.10), cy + int(cr * 0.34))
    p3 = (cx + int(cr * 0.46), cy - int(cr * 0.28))
    stroke_w = max(8, int(size * 0.056))
    cd.line([p1, p2, p3], fill=(255, 255, 255, 255), width=stroke_w, joint="curve")
    # Rounded end caps
    cap_r = stroke_w // 2
    for px_c, py_c in (p1, p2, p3):
        cd.ellipse([px_c - cap_r, py_c - cap_r, px_c + cap_r, py_c + cap_r], fill=(255, 255, 255, 255))

    canvas.alpha_composite(chk_layer)
    return canvas


import io
import struct


def encode_dib_ico_frame(img: Image.Image) -> bytes:
    """Encode an RGBA image as a 32-bit bottom-up BGRA DIB BMP with 1-bit AND mask for Win32 .ico."""
    rgba = img.convert("RGBA")
    w, h = rgba.size
    px = rgba.load()

    # XOR bitmap: bottom-up BGRA
    xor = bytearray(w * h * 4)
    idx = 0
    for y in range(h - 1, -1, -1):
        for x in range(w):
            r, g, b, a = px[x, y]
            xor[idx] = b
            xor[idx + 1] = g
            xor[idx + 2] = r
            xor[idx + 3] = a
            idx += 4

    # AND mask: 1-bit per pixel, bottom-up, row padded to 4-byte boundary
    and_stride = ((w + 31) // 32) * 4
    and_mask = bytearray(and_stride * h)
    for row_idx, y in enumerate(range(h - 1, -1, -1)):
        base = row_idx * and_stride
        for x in range(w):
            _, _, _, a = px[x, y]
            if a < 128:
                and_mask[base + (x >> 3)] |= 0x80 >> (x & 7)

    # BITMAPINFOHEADER (40 bytes): height is doubled to account for XOR + AND masks
    bih = struct.pack(
        "<IiiHHIIiiII",
        40,
        w,
        h * 2,
        1,
        32,
        0,
        len(xor) + len(and_mask),
        0,
        0,
        0,
        0,
    )
    return bih + bytes(xor) + bytes(and_mask)


def build_win32_ico(master: Image.Image) -> bytes:
    """Build Win32-compliant multi-resolution ICO: BMP DIB for 16..128px and PNG for 256px."""
    bmp_sizes = [16, 24, 32, 48, 64, 128]
    entries = []
    blobs = []

    for s in bmp_sizes:
        frame = master.resize((s, s), Image.Resampling.LANCZOS)
        blob = encode_dib_ico_frame(frame)
        entries.append((s, s, 1, 32, len(blob)))
        blobs.append(blob)

    frame_256 = master.resize((256, 256), Image.Resampling.LANCZOS)
    png_buf = io.BytesIO()
    frame_256.save(png_buf, format="PNG")
    png_blob = png_buf.getvalue()
    entries.append((0, 0, 1, 32, len(png_blob)))  # 0 means 256 in ICO directory
    blobs.append(png_blob)

    header = struct.pack("<HHH", 0, 1, len(entries))
    offset = 6 + 16 * len(entries)
    dir_bytes = bytearray()
    for w, h, planes, bpp, size in entries:
        dir_bytes.extend(struct.pack("<BBBBHHII", w, h, 0, 0, planes, bpp, size, offset))
        offset += size

    return header + bytes(dir_bytes) + b"".join(blobs)


def main() -> None:
    ASSETS_DIR.mkdir(parents=True, exist_ok=True)
    STATIC_DIR.mkdir(parents=True, exist_ok=True)

    master = render_icon(1024)
    icon_256 = master.resize((256, 256), Image.Resampling.LANCZOS)
    icon_256.save(STATIC_DIR / "icon-256.png", format="PNG")

    ico_bytes = build_win32_ico(master)
    ico_path = ASSETS_DIR / "app.ico"
    ico_path.write_bytes(ico_bytes)

    # Identical copy for embedded web UI favicon
    (STATIC_DIR / "favicon.ico").write_bytes(ico_bytes)

    print(f"Generated {ico_path} ({ico_path.stat().st_size} bytes)")
    print(f"Generated {STATIC_DIR / 'favicon.ico'} ({(STATIC_DIR / 'favicon.ico').stat().st_size} bytes)")
    print(f"Generated {STATIC_DIR / 'icon-256.png'} ({(STATIC_DIR / 'icon-256.png').stat().st_size} bytes)")


if __name__ == "__main__":
    main()
