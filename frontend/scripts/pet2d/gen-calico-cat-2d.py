#!/usr/bin/env python3
# Workbench 2D 桌宠：Q 版三花小猫（calico-cat）素材生成器
# 依据用户 2026-12-16 参考图与审核通过的设计方案 CHARACTER_DESIGN.md 绘制。
# 纯 PIL 矢量风格程序化绘制（3x 超采样），输出透明 352x352 帧、多 Sheet WebP 与 manifest。
import os, json, math, sys
from PIL import Image, ImageDraw, ImageChops

S = 3
FRAME = 352
W = FRAME * S

# palette
OUTLINE = (58, 45, 38, 255)
WHITE = (255, 252, 246, 255)
WHITE_SHADE = (242, 231, 220, 255)
ORANGE = (238, 165, 64, 255)
ORANGE_HI = (247, 190, 100, 255)
ORANGE_SHADE = (224, 147, 50, 255)
DARK = (52, 47, 45, 255)
DARK_HI = (78, 71, 67, 255)
PINK = (242, 167, 160, 255)
PINK_DARK = (224, 137, 136, 255)
EYE = (35, 30, 28, 255)
EYE_SOFT = (82, 66, 58, 255)

def rgb(c, a=None):
    return (c[0], c[1], c[2], 255 if a is None else a)

def catmull(points, closed=True, steps=12):
    pts = [tuple(p) for p in points]
    n = len(pts)
    if n < 2:
        return pts
    res = []
    if closed:
        for i in range(n):
            p0 = pts[(i - 1) % n]
            p1 = pts[i]
            p2 = pts[(i + 1) % n]
            p3 = pts[(i + 2) % n]
            for s in range(steps):
                t = s / steps
                t2, t3 = t * t, t * t * t
                x = 0.5 * ((2 * p1[0]) + (-p0[0] + p2[0]) * t + (2 * p0[0] - 5 * p1[0] + 4 * p2[0] - p3[0]) * t2 + (-p0[0] + 3 * p1[0] - 3 * p2[0] + p3[0]) * t3)
                y = 0.5 * ((2 * p1[1]) + (-p0[1] + p2[1]) * t + (2 * p0[1] - 5 * p1[1] + 4 * p2[1] - p3[1]) * t2 + (-p0[1] + 3 * p1[1] - 3 * p2[1] + p3[1]) * t3)
                res.append((x, y))
    else:
        ext = [pts[0]] + pts + [pts[-1]]
        for i in range(1, len(ext) - 2):
            p0, p1, p2, p3 = ext[i - 1], ext[i], ext[i + 1], ext[i + 2]
            for s in range(steps):
                t = s / steps
                t2, t3 = t * t, t * t * t
                x = 0.5 * ((2 * p1[0]) + (-p0[0] + p2[0]) * t + (2 * p0[0] - 5 * p1[0] + 4 * p2[0] - p3[0]) * t2 + (-p0[0] + 3 * p1[0] - 3 * p2[0] + p3[0]) * t3)
                y = 0.5 * ((2 * p1[1]) + (-p0[1] + p2[1]) * t + (2 * p0[1] - 5 * p1[1] + 4 * p2[1] - p3[1]) * t2 + (-p0[1] + 3 * p1[1] - 3 * p2[1] + p3[1]) * t3)
                res.append((x, y))
        res.append(pts[-1])
    return res

def sc(pts, k=1.0, dx=0.0, dy=0.0):
    return [((x * k + dx) * S, (y * k + dy) * S) for x, y in pts]

def poly_fill(draw, pts, fill):
    draw.polygon(pts, fill=fill)

def stroke_closed(draw, pts, color, width):
    if len(pts) < 2:
        return
    w = max(1, int(round(width * S)))
    draw.line(pts + [pts[0], pts[1]], fill=color, width=w, joint='curve')
    r = w / 2.0
    for p in (pts[0], pts[-1]):
        draw.ellipse([p[0] - r, p[1] - r, p[0] + r, p[1] + r], fill=color)

def stroke_open(draw, pts, color, width, caps=True):
    if len(pts) < 2:
        return
    w = max(1, int(round(width * S)))
    draw.line(pts, fill=color, width=w, joint='curve')
    if caps:
        r = w / 2.0
        for p in (pts[0], pts[-1]):
            draw.ellipse([p[0] - r, p[1] - r, p[0] + r, p[1] + r], fill=color)

def shape(draw, ctrl, fill, outline=OUTLINE, ow=5.6, closed=True, steps=12, k=1.0, dx=0.0, dy=0.0):
    pts = sc(catmull(ctrl, closed=closed, steps=steps), k, dx, dy)
    if closed:
        draw.polygon(pts, fill=fill)
        if outline and ow > 0:
            stroke_closed(draw, pts, outline, ow)
    else:
        stroke_open(draw, pts, fill, ow, caps=True)
    return pts

def capsule(draw, x1, y1, x2, y2, width, fill=WHITE, ow=5.4, dx=0.0, dy=0.0, k=1.0):
    """width = outer total width (final px); ow = outline thickness on each side."""
    p1 = ((x1 * k + dx) * S, (y1 * k + dy) * S)
    p2 = ((x2 * k + dx) * S, (y2 * k + dy) * S)
    outer_w = width
    inner_w = max(1.5, width - 2 * ow)
    if ow > 0:
        stroke_open(draw, [p1, p2], OUTLINE, outer_w, caps=True)
    stroke_open(draw, [p1, p2], fill, inner_w, caps=True)

def clip_patches(target, shapes_fn, mask_pts):
    lay = Image.new('RGBA', target.size, (0, 0, 0, 0))
    ld = ImageDraw.Draw(lay)
    shapes_fn(ld)
    mask = Image.new('L', target.size, 0)
    md = ImageDraw.Draw(mask)
    md.polygon(mask_pts, fill=255)
    a = ImageChops.multiply(lay.getchannel('A'), mask)
    lay.putalpha(a)
    target.alpha_composite(lay)



def draw_fg_limb(canvas, ctrl_points, width, end_paw=None, dx=0.0, dy=0.0):
    """Draw outlined bent arm/leg with optional round paw at end, in final-coord space."""
    d = ImageDraw.Draw(canvas)
    pts = [((x + dx) * S, (y + dy) * S) for x, y in ctrl_points]
    outer = width + 5.2 * 2
    inner = width
    # outer silhouette
    stroke_open(d, pts, OUTLINE, outer, caps=True)
    if end_paw:
        px, py, rx, ry = end_paw
        ex, ey = (px + dx) * S, (py + dy) * S
        r = max(rx, ry) * S + 2.0 * S
        d.ellipse([ex - r, ey - r, ex + r, ey + r], fill=OUTLINE)
    # inner fill
    stroke_open(d, pts, WHITE, inner, caps=True)
    if end_paw:
        px, py, rx, ry = end_paw
        ex, ey = (px + dx) * S, (py + dy) * S
        d.ellipse([ex - rx * S, ey - ry * S, ex + rx * S, ey + ry * S], fill=WHITE)
        # outline ring
        d.ellipse([ex - rx * S, ey - ry * S, ex + rx * S, ey + ry * S], outline=OUTLINE, width=int(5.0 * S))
        # redraw fill inside to keep outline clean (ellipse outline is centered)
    return

# ---------------- Head ----------------
HEAD_CTRL = [
    (176, 100), (232, 108), (256, 146), (252, 188), (226, 220),
    (176, 234), (126, 220), (100, 188), (96, 146), (120, 108),
]
HEAD_BLACK_CTRL = [
    (178, 92), (120, 92), (86, 118), (88, 150), (108, 152),
    (126, 134), (150, 126), (166, 108),
]
HEAD_ORANGE_CTRL = [
    (184, 92), (242, 96), (268, 122), (266, 154), (246, 154),
    (226, 134), (204, 126), (190, 108),
]
EAR_L_OUT = [(122, 128), (104, 104), (96, 72), (104, 60), (122, 78), (152, 106), (142, 128)]
EAR_L_IN = [(125, 118), (113, 101), (108, 81), (113, 75), (132, 103)]
EAR_R_OUT = [(230, 128), (248, 104), (256, 72), (248, 60), (230, 78), (200, 106), (210, 128)]
EAR_R_IN = [(227, 118), (239, 101), (244, 81), (239, 75), (220, 103)]

def render_head(pose):
    """Render head in natural coords on transparent high-res canvas."""
    img = Image.new('RGBA', (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    eye_mode = pose.get('eye_mode', 'open')
    eye_open = max(0.0, min(1.0, pose.get('eye_open', 1.0)))
    look_x = pose.get('look_x', 0.0)
    look_y = pose.get('look_y', 0.0)
    mouth_open = max(0.0, min(1.0, pose.get('mouth_open', 0.0)))
    ear_tilt = pose.get('ear_tilt', 0.0)

    # ears (behind head)
    def draw_ear(ctrl_out, ctrl_in, color, inner_shift=0.0):
        # slight rotate ear around base if needed (offset tip)
        def tilted(ctrl):
            out = []
            for x, y in ctrl:
                # pivot near head top (176, 128); apply small horizontal shift proportional to distance from pivot y
                f = max(0.0, (128 - y) / 70.0)
                out.append((x + ear_tilt * f + inner_shift, y + abs(ear_tilt) * f * 0.25))
            return out
        shape(d, tilted(ctrl_out), color, outline=OUTLINE, ow=5.4)
        shape(d, tilted(ctrl_in), PINK, outline=PINK_DARK, ow=1.4)

    draw_ear(EAR_L_OUT, EAR_L_IN, DARK)
    draw_ear(EAR_R_OUT, EAR_R_IN, ORANGE)

    # head fill
    head_pts = sc(catmull(HEAD_CTRL, closed=True, steps=14))
    d.polygon(head_pts, fill=WHITE)
    # patches clipped inside head
    def patches(pd):
        pd.polygon(sc(catmull(HEAD_BLACK_CTRL, True, 14)), fill=DARK)
        pd.polygon(sc(catmull(HEAD_ORANGE_CTRL, True, 14)), fill=ORANGE)
    clip_patches(img, patches, head_pts)
    d = ImageDraw.Draw(img)
    # subtle soft shade along head lower band (very light)
    # head outline
    stroke_closed(d, head_pts, OUTLINE, 5.8)

    # eyes
    eye_ys = 158
    for cx, mirror in ((136, -1), (216, 1)):
        cy = eye_ys
        if eye_mode == 'closed' or eye_open <= 0.12:
            # closed eyelid curve (gently curved downward)
            pts = []
            for i in range(13):
                u = i / 12
                x = cx - 20 + 40 * u
                y = cy + 6 - 10 * (u - 0.5) ** 2 * 4 * -1  # curve slightly upward at ends? use slight arch
                # simple gentle curve: center lower than ends for sleeping? choose center y+5
                y = cy + 2 + 5 * (1 - math.pow(2 * u - 1, 2))
                pts.append(((x) * S, (y) * S))
            stroke_open(d, pts, OUTLINE, 4.0)
        elif eye_mode == 'happy':
            pts = []
            for i in range(13):
                u = i / 12
                x = cx - 20 + 40 * u
                y = cy + 6 - 9 * (1 - math.pow(2 * u - 1, 2))
                pts.append(((x) * S, (y) * S))
            stroke_open(d, pts, OUTLINE, 4.2)
        else:
            ry = 23.0 * max(0.12, eye_open)
            rx = 22.0
            box = [((cx - rx)) * S, (cy - ry) * S, ((cx + rx)) * S, (cy + ry) * S]
            d.ellipse(box, fill=EYE)
            if eye_open > 0.35:
                # lower subtle warm reflection
                d.ellipse([((cx - 12) + look_x * 3) * S, (cy + 8 - look_y * 2) * S, ((cx + 12) + look_x * 3) * S, (cy + 20 * eye_open - look_y * 2) * S], fill=(66, 54, 48, 255))
                # main highlight upper-left
                hr = 6.6 * (0.85 + 0.15 * eye_open)
                hx = cx - 7 + look_x * 4.0
                hy = cy - 8 + look_y * 3.0
                d.ellipse([(hx - hr) * S, (hy - hr) * S, (hx + hr) * S, (hy + hr) * S], fill=(255, 255, 255, 255))
                # secondary small highlight lower-right
                hr2 = 2.3
                hx2 = cx + 7 + look_x * 3.0
                hy2 = cy + 8 + look_y * 2.0
                d.ellipse([(hx2 - hr2) * S, (hy2 - hr2) * S, (hx2 + hr2) * S, (hy2 + hr2) * S], fill=(255, 255, 255, 220))
            elif eye_open > 0.12:
                # squint line hint
                pass

    # nose (rounded pink little triangle)
    nose_pts = sc(catmull([(169, 177), (176, 175), (183, 177), (180, 183), (176, 187), (172, 183)], True, 8))
    d.polygon(nose_pts, fill=PINK)
    stroke_closed(d, nose_pts, OUTLINE, 1.7)

    # mouth
    if mouth_open > 0.35:
        # small open pink mouth below nose (optional)
        m = sc(catmull([(176, 188), (185, 194), (176, 203), (167, 194)], True, 8))
        d.polygon(m, fill=(232, 138, 143, 255))
        stroke_closed(d, m, OUTLINE, 2.4)
    else:
        # small w smile
        left = sc(catmull([(176, 189), (171, 195), (163, 193)], False, 8))
        right = sc(catmull([(176, 189), (181, 195), (189, 193)], False, 8))
        stroke_open(d, left, OUTLINE, 2.7)
        stroke_open(d, right, OUTLINE, 2.7)
    return img


# ---------------- Body / limbs / tail ----------------
BODY_CTRL = [
    (176, 202), (222, 212), (240, 250), (236, 292),
    (210, 314), (176, 321), (142, 314), (116, 292),
    (112, 250), (130, 212),
]
BODY_ORANGE_CTRL = [
    (214, 214), (244, 226), (246, 270), (232, 296),
    (214, 278), (206, 248), (204, 224),
]
BODY_DARK_CTRL = [
    (122, 218), (144, 208), (140, 242), (124, 268),
    (110, 252), (110, 228),
]

TAIL_BASE_CTRL = [
    (224, 294), (264, 304), (292, 276), (290, 232), (270, 204), (257, 186)
]

def draw_tail(layer, pose):
    d = ImageDraw.Draw(layer)
    sway = pose.get('tail_sway', 0.0)
    lift = pose.get('tail_lift', 0.0)
    mode = pose.get('tail_mode', 'normal')
    dx = pose.get('body_dx', 0.0)
    dy = pose.get('body_dy', 0.0)
    if mode == 'hang':
        ctrl = [
            (222, 286), (256, 302), (282, 306), (296, 290 + sway * 0.6),
            (302, 264 + sway), (294, 244 + sway * 0.8), (282, 242 + sway)
        ]
    else:
        ctrl = [
            TAIL_BASE_CTRL[0],
            TAIL_BASE_CTRL[1],
            (TAIL_BASE_CTRL[2][0] + sway * 0.5, TAIL_BASE_CTRL[2][1] - lift * 0.4),
            (TAIL_BASE_CTRL[3][0] + sway, TAIL_BASE_CTRL[3][1] - lift),
            (TAIL_BASE_CTRL[4][0] + sway * 1.1, TAIL_BASE_CTRL[4][1] - lift * 1.2),
            (TAIL_BASE_CTRL[5][0] + sway * 1.2, TAIL_BASE_CTRL[5][1] - lift * 1.4),
        ]
    pts = sc(catmull(ctrl, closed=False, steps=16), 1.0, dx, dy)
    outer_w = 25.0
    inner_w = 15.5
    stroke_open(d, pts, OUTLINE, outer_w)
    stroke_open(d, pts, ORANGE, inner_w)
    # dark bands segments by point index fractions
    n = len(pts)
    def seg(a, b):
        i0 = max(0, int(round((n - 1) * a)))
        i1 = min(n - 1, int(round((n - 1) * b)))
        return pts[i0:i1 + 1]
    for a, b in ((0.20, 0.35), (0.52, 0.66), (0.84, 1.0)):
        spts = seg(a, b)
        if len(spts) >= 2:
            stroke_open(d, spts, DARK, inner_w)
    # subtle orange highlight along tail? skip for flat style

def draw_leg_behind(draw, cx, top, bottom, width, pose, key, pre=''):
    """Draw stubby leg capsule behind body (or foreground depending)."""
    p = pose.get('legs', {}).get(key, {})
    dx = pose.get('body_dx', 0.0) + p.get('dx', 0.0)
    dy = pose.get('body_dy', 0.0) + p.get('dy', 0.0)
    ang = math.radians(p.get('ang', 0.0))
    # base top/bottom relative to body, rotate around top
    lx = p.get('x', 0.0)
    x = cx + lx
    y1 = top + p.get('top_shift', 0.0)
    y2 = bottom + p.get('len_shift', 0.0)
    if key.startswith('F'):
        y1 = min(y1, y2 - 8)
    # rotate around top point
    def rot(px, py):
        rx = (px - x) * math.cos(ang) - (py - y1) * math.sin(ang) + x
        ry = (px - x) * math.sin(ang) + (py - y1) * math.cos(ang) + y1
        return rx, ry
    x2, y2r = rot(x, y2)
    capsule(draw, x, y1, x2, y2r, width, WHITE, 5.0, dx, dy)
    # little paw pad-ish toe lines at end
    return x2 + dx, y2r + dy

def draw_leg_foreground(layer, x1, y1, x2, y2, width, pose):
    d = ImageDraw.Draw(layer)
    dx = pose.get('body_dx', 0.0)
    dy = pose.get('body_dy', 0.0)
    capsule(d, x1, y1, x2, y2, width, WHITE, 5.0, dx, dy)

def render_body(pose, mode='stand'):
    img = Image.new('RGBA', (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    bx = pose.get('body_dx', 0.0)
    by = pose.get('body_dy', 0.0)
    sx = pose.get('body_sx', 1.0)
    sy = pose.get('body_sy', 1.0)
    legs = pose.get('legs', {})

    if mode == 'sleep':
        return render_body_sleep(pose)

    if mode == 'sit' or pose.get('_sit'):
        # tail behind
        draw_tail(img, pose)
        # back feet (side small feet, partly tucked beside body)
        for cx, key in ((122, 'BL'), (230, 'BR')):
            p = legs.get(key, {})
            dx = bx + p.get('dx', 0)
            dy = by + p.get('dy', 0)
            capsule(d, cx, 306, cx + p.get('x', 0) * 0.5, 315, 24, WHITE, 4.6, dx, dy)
        # body rounded sitting
        body_ctrl = [
            (176, 200), (222, 210), (242, 252), (238, 294),
            (214, 316), (176, 323), (138, 316), (114, 294),
            (110, 252), (130, 210),
        ]
        # apply scale around center (176, 262)
        def tf_ctrl(ctrl):
            out = []
            for x, y in ctrl:
                out.append((176 + (x - 176) * sx, 262 + (y - 262) * sy))
            return out
        bctrl = tf_ctrl(body_ctrl)
        bpts = sc(catmull(bctrl, True, 14), 1.0, bx, by)
        d.polygon(bpts, fill=WHITE)
        def patches(pd):
            # orange side patch
            oc = tf_ctrl(BODY_ORANGE_CTRL)
            pd.polygon(sc(catmull(oc, True, 14), 1.0, bx, by), fill=ORANGE)
            dc = tf_ctrl(BODY_DARK_CTRL)
            pd.polygon(sc(catmull(dc, True, 14), 1.0, bx, by), fill=DARK)
        clip_patches(img, patches, bpts)
        d = ImageDraw.Draw(img)
        stroke_closed(d, bpts, OUTLINE, 5.8)
        # head shadow on chest (soft)
        # front legs foreground straight down (slightly shorter, rounded paws)
        for cx, key in ((158, 'FL'), (194, 'FR')):
            p = legs.get(key, {})
            raise_amt = p.get('raise', 0.0)
            ldx = bx + p.get('dx', 0)
            ldy = by + p.get('dy', 0)
            if raise_amt <= 0.05:
                capsule(d, cx, 280, cx + p.get('x', 0) * 0.2, 315, 25, WHITE, 4.7, ldx, ldy)
            # raised paw handled later foreground (groom)
        return img

    # ---------- standing / drag / jump / stretch / paw ----------
    # tail behind
    draw_tail(img, pose)
    # back legs behind body
    for cx, key, top, bot, width in ((122, 'BL', 294, 314, 27), (230, 'BR', 294, 314, 27),
                                     (157, 'FL', 282, 314.5, 26), (195, 'FR', 282, 314.5, 26)):
        p = legs.get(key, {})
        if p.get('raise', 0.0) > 0.05:
            continue
        draw_leg_behind(d, cx, top, bot, width, pose, key)

    # body shape
    def tf_body(ctrl):
        out = []
        for x, y in ctrl:
            out.append((176 + (x - 176) * sx, 262 + (y - 262) * sy))
        return out
    bctrl = tf_body(BODY_CTRL)
    bpts = sc(catmull(bctrl, True, 14), 1.0, bx, by)
    d.polygon(bpts, fill=WHITE)
    def patches(pd):
        pd.polygon(sc(catmull(tf_body(BODY_ORANGE_CTRL), True, 14), 1.0, bx, by), fill=ORANGE)
        pd.polygon(sc(catmull(tf_body(BODY_DARK_CTRL), True, 14), 1.0, bx, by), fill=DARK)
    clip_patches(img, patches, bpts)
    d = ImageDraw.Draw(img)
    # soft under-head shade clipped to body top
    shade = Image.new('RGBA', img.size, (0, 0, 0, 0))
    sd = ImageDraw.Draw(shade)
    # shade ellipse near top center
    sd.ellipse(sc([(132, 202), (220, 222), (220, 242), (132, 230)])[0] + sc([(132, 202), (220, 222), (220, 242), (132, 230)])[2], fill=(236, 222, 208, 90)) if False else None
    stroke_closed(d, bpts, OUTLINE, 5.8)

    return img


def render_body_sleep(pose):
    img = Image.new('RGBA', (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    t = pose.get('t', 0.0)
    breath = pose.get('breath', 0.0)
    # curled oval body baseline ~331 (shifted up 8px to keep safe bottom margin)
    # body big oval on right, head on left front
    body_ctrl = [
        (150, 294), (188, 264), (252, 256), (292, 268), (306, 296),
        (286, 318), (216, 323), (164, 318),
    ]
    # breathing slightly scales body
    def tf(ctrl, sy=1.0):
        out = []
        for x, y in ctrl:
            out.append((176 + (x - 176) * (1 + 0.015 * breath), 292 + (y - 292) * sy))
        return out
    bpts = sc(catmull(tf(body_ctrl, 1.0 + 0.022 * breath), True, 14))
    d.polygon(bpts, fill=WHITE)
    def patches(pd):
        # orange patch on back
        pd.polygon(sc(catmull([(248, 258), (286, 262), (306, 292), (286, 306), (260, 292), (242, 278)], True, 14)), fill=ORANGE)
        # dark patch on back near tail
        pd.polygon(sc(catmull([(200, 268), (238, 266), (244, 288), (212, 292), (194, 282)], True, 14)), fill=DARK)
    clip_patches(img, patches, bpts)
    d = ImageDraw.Draw(img)
    stroke_closed(d, bpts, OUTLINE, 5.8)
    # tail wrapping around front bottom: rings orange/dark
    tail_ctrl = [
        (190, 308), (246, 315), (286, 308), (300, 290), (290, 274), (268, 268)
    ]
    pts = sc(catmull(tail_ctrl, False, 16))
    stroke_open(d, pts, OUTLINE, 24)
    stroke_open(d, pts, ORANGE, 15)
    n = len(pts)
    for a, b in ((0.18, 0.34), (0.5, 0.64), (0.82, 1.0)):
        i0 = int(round((n - 1) * a)); i1 = int(round((n - 1) * b))
        if i1 > i0:
            stroke_open(d, pts[i0:i1 + 1], DARK, 15)
    # small front paws tucked under chin area (left bottom)
    for cx in (108, 146):
        capsule(d, cx, 296, cx + 2, 310, 24, WHITE, 4.6)
    return img


def compose_frame(pose, mode='stand'):
    """Compose body + head + foreground raised paws; returns high-res RGBA."""
    body = render_body(pose, mode)
    head = render_head(pose)
    # rotate head around neck pivot (176, 225)
    tilt = pose.get('head_tilt', 0.0)
    if abs(tilt) > 0.01:
        head = head.rotate(-tilt, resample=Image.BICUBIC, center=(176 * S, 225 * S))
    canvas = Image.new('RGBA', (W, W), (0, 0, 0, 0))
    canvas.alpha_composite(body)
    bx0 = pose.get('body_dx', 0.0)
    by0 = pose.get('body_dy', 0.0)
    for limb in pose.get('_fg_limbs_body', []):
        draw_fg_limb(canvas, limb['points'], limb.get('width', 23), limb.get('paw'), bx0, by0)
    # paste head shifted
    hdx = pose.get('body_dx', 0.0) + pose.get('head_dx', 0.0)
    hdy = pose.get('body_dy', 0.0) + pose.get('head_dy', 0.0)
    if abs(hdx) > 0.001 or abs(hdy) > 0.001:
        # shift head layer by integer high-res pixels
        shifted = Image.new('RGBA', (W, W), (0, 0, 0, 0))
        shifted.alpha_composite(head, (int(round(hdx * S)), int(round(hdy * S))))
        head = shifted
    canvas.alpha_composite(head)

    # foreground limbs after head (waving paw / grooming paw in front of face/cheek)
    for limb in pose.get('_fg_limbs', []):
        draw_fg_limb(canvas, limb['points'], limb.get('width', 23), limb.get('paw'), bx0, by0)
    return canvas


# ---------------- Poses / Actions ----------------
def base_pose():
    return {
        'body_dx': 0.0, 'body_dy': 0.0, 'body_sx': 1.0, 'body_sy': 1.0,
        'head_dx': 0.0, 'head_dy': 0.0, 'head_tilt': 0.0,
        'eye_open': 1.0, 'eye_mode': 'open', 'look_x': 0.0, 'look_y': 0.0,
        'mouth_open': 0.0, 'ear_tilt': 0.0,
        'tail_sway': 0.0, 'tail_lift': 0.0, 'tail_mode': 'normal',
        'legs': {k: {'dx': 0.0, 'dy': 0.0, 'ang': 0.0, 'x': 0.0, 'top_shift': 0.0, 'len_shift': 0.0, 'raise': 0.0} for k in ('FL', 'FR', 'BL', 'BR')},
        't': 0.0, 'breath': 0.0,
        '_fg_limbs': [], '_fg_limbs_body': [],
    }

def smoothstep(a, b, x):
    if a == b:
        return 1.0 if x >= b else 0.0
    u = max(0.0, min(1.0, (x - a) / (b - a)))
    return u * u * (3 - 2 * u)

def interp_keys(t, keys):
    """keys: list of (t, value_or_dict) sorted; smooth interpolation for numbers/dicts."""
    if t <= keys[0][0]:
        return keys[0][1]
    if t >= keys[-1][0]:
        return keys[-1][1]
    for i in range(len(keys) - 1):
        t0, v0 = keys[i]; t1, v1 = keys[i + 1]
        if t0 <= t <= t1:
            u = smoothstep(t0, t1, t)
            if isinstance(v0, dict):
                out = {}
                for k in v0:
                    a = v0[k]; b = v1.get(k, v0[k])
                    if isinstance(a, (int, float)) and isinstance(b, (int, float)):
                        out[k] = a + (b - a) * u
                    else:
                        out[k] = b if u >= 0.5 else a
                return out
            return v0 + (v1 - v0) * u
    return keys[-1][1]

def apply_legs(pose, vals):
    for k, v in vals.items():
        pose['legs'][k].update(v)

def make_pose(action, i, n):
    t = i / n if action not in ('jump', 'paw', 'stretch') else (i / (n - 1) if n > 1 else 0.0)
    p = base_pose()
    p['t'] = t
    two_pi = 2 * math.pi
    if action == 'idle':
        ph = two_pi * t
        breath = math.sin(ph)
        p['breath'] = breath
        p['body_sy'] = 1.0 + 0.018 * breath
        p['body_sx'] = 1.0 - 0.008 * breath
        p['head_dy'] = -1.8 * breath
        p['head_tilt'] = 2.0 * math.sin(ph * 0.5) ** 2 - 0.9
        p['tail_sway'] = 8.0 * math.sin(ph + 0.4)
        p['tail_lift'] = 3.0 * math.sin(ph + 0.4)
        p['ear_tilt'] = 1.0 * math.sin(ph)
        # blinks at frames ~9 and ~20
        if i in (9,): p['eye_open'] = 0.25
        if i in (10, 20): p['eye_open'] = 0.0; p['eye_mode'] = 'closed'
        if i in (21,): p['eye_open'] = 0.45
        # tiny paw idle
        apply_legs(p, {'FL': {'dy': -0.5 * max(0, breath)}, 'FR': {'dy': -0.5 * max(0, breath)}})
    elif action == 'look':
        ph = two_pi * t
        tilt = 8.0 * math.sin(ph)
        p['head_tilt'] = tilt
        p['head_dx'] = 1.8 * math.sin(ph)
        p['look_x'] = 0.9 * math.sin(ph)
        p['look_y'] = 0.4 * math.sin(ph + math.pi / 2)
        p['ear_tilt'] = 2.5 * math.sin(ph)
        p['tail_sway'] = 7.0 * math.sin(ph + 0.8)
        p['body_sy'] = 1.0 + 0.01 * math.sin(ph * 2)
        p['eye_open'] = 1.0
        if i == 10: p['eye_open'] = 0.0; p['eye_mode'] = 'closed'
    elif action == 'sit':
        ph = two_pi * t
        breath = math.sin(ph)
        p['_sit'] = True
        p['body_sy'] = 1.0 + 0.015 * breath
        p['head_dy'] = -1.2 * breath
        p['head_tilt'] = 2.0 + 1.2 * math.sin(ph)
        p['tail_sway'] = 6.0 * math.sin(ph + 0.5)
        p['tail_lift'] = -2.0 * math.sin(ph + 0.5)
        if i in (7,): p['eye_open'] = 0.0; p['eye_mode'] = 'closed'
        if i == 8: p['eye_open'] = 0.35
    elif action == 'walk':
        ph = two_pi * t
        s = math.sin(ph)
        p['body_dy'] = -3.2 * abs(s) - 1.0
        p['body_sy'] = 1.0 + 0.018 * math.sin(ph * 2)
        p['body_dx'] = 1.6 * math.sin(ph)
        p['head_dy'] = -1.3 * abs(s)
        p['head_tilt'] = 2.6 * math.sin(ph)
        p['head_dx'] = 2.5
        p['tail_sway'] = 8.5 * math.sin(ph + 0.5)
        p['tail_lift'] = 5.0 * math.sin(ph + 0.5)
        p['ear_tilt'] = 2.0 * math.sin(ph * 2)
        # legs alternating: FL & BR in phase, FR & BL opposite
        apply_legs(p, {
            'FL': {'dy': -7.0 * max(0, s), 'ang': 12 * s, 'x': 3.0 * s, 'len_shift': -2 * max(0, s)},
            'FR': {'dy': -7.0 * max(0, -s), 'ang': 12 * (-s), 'x': 3.0 * (-s), 'len_shift': -2 * max(0, -s)},
            'BL': {'dy': -4.5 * max(0, -s), 'ang': -9 * s, 'x': -2.5 * s},
            'BR': {'dy': -4.5 * max(0, s), 'ang': -9 * (-s), 'x': -2.5 * (-s)},
        })
        p['eye_open'] = 0.95 if i != 6 else 0.55
    elif action == 'run':
        ph = two_pi * t
        s = math.sin(ph)
        p['body_dy'] = -5.5 * abs(s) - 2.0
        p['body_sy'] = 1.0 + 0.025 * math.sin(ph * 2)
        p['body_dx'] = 2.8 * math.sin(ph)
        p['head_dy'] = -2.0 * abs(s) - 1.5
        p['head_tilt'] = 3.5 * math.sin(ph)
        p['head_dx'] = 5.0
        p['tail_sway'] = 8.5 * math.sin(ph + 0.4)
        p['tail_lift'] = 9.0 * math.sin(ph + 0.4) + 5
        p['ear_tilt'] = -3.5 + 2.5 * math.sin(ph * 2)
        apply_legs(p, {
            'FL': {'dy': -11.0 * max(0, s), 'ang': 18 * s, 'x': 4.0 * s, 'len_shift': -4 * max(0, s)},
            'FR': {'dy': -11.0 * max(0, -s), 'ang': 18 * (-s), 'x': 4.0 * (-s), 'len_shift': -4 * max(0, -s)},
            'BL': {'dy': -8.0 * max(0, -s), 'ang': -14 * s, 'x': -3.5 * s, 'len_shift': -2 * max(0, -s)},
            'BR': {'dy': -8.0 * max(0, s), 'ang': -14 * (-s), 'x': -3.5 * (-s), 'len_shift': -2 * max(0, s)},
        })
        p['eye_open'] = 0.95
        p['mouth_open'] = 0.0
    elif action == 'sleep':
        p['t'] = t
        p['breath'] = math.sin(two_pi * t)
        p['tail_sway'] = 0
        p['eye_mode'] = 'closed'
        p['eye_open'] = 0.0
        # sleeping head pose set after head natural render? We'll handle separately via sleep head transform
        p['head_tilt'] = -12.0 + 1.2 * math.sin(two_pi * t)
        p['head_dx'] = -34.0
        p['head_dy'] = 76.0 + 1.5 * math.sin(two_pi * t)
        # also scale? head layer natural 352; sleeping curled head should be slightly smaller? leave
        if i in (5, 6):
            p['ear_tilt'] = 2.5
    elif action == 'jump':
        keys_dy = [(0.0, 0.0), (0.12, 0.0), (0.24, -9.0), (0.42, -26.0), (0.58, -19.0), (0.72, -3.0), (0.80, 0.0), (0.90, 0.0), (1.0, 0.0)]
        keys_sy = [(0.0, 1.0), (0.12, 0.84), (0.24, 1.08), (0.42, 1.03), (0.58, 1.0), (0.72, 0.98), (0.80, 0.82), (0.90, 1.03), (1.0, 1.0)]
        keys_sx = [(0.0, 1.0), (0.12, 1.10), (0.24, 0.94), (0.42, 0.98), (0.58, 1.0), (0.72, 1.0), (0.80, 1.12), (0.90, 0.98), (1.0, 1.0)]
        keys_hdy = [(0.0, 0.0), (0.12, 5.0), (0.24, -2.0), (0.42, -2.0), (0.58, -1.0), (0.72, 1.0), (0.80, 5.0), (0.90, -1.0), (1.0, 0.0)]
        p['body_dy'] = interp_keys(t, keys_dy)
        p['body_sy'] = interp_keys(t, keys_sy)
        p['body_sx'] = interp_keys(t, keys_sx)
        p['head_dy'] = interp_keys(t, keys_hdy)
        p['tail_sway'] = 4.0 * math.sin(two_pi * t) + 3
        p['tail_lift'] = interp_keys(t, [(0.0, 0.0), (0.24, 8.0), (0.42, 14.0), (0.7, 6.0), (0.8, -2.0), (1.0, 0.0)])
        # legs tuck in air; stretch on crouch/landing
        tuck = interp_keys(t, [(0.0, 0.0), (0.12, 0.0), (0.24, 1.0), (0.42, 1.0), (0.58, 0.7), (0.72, 0.2), (0.8, 0.0), (1.0, 0.0)])
        apply_legs(p, {
            'FL': {'dy': -10.0 * tuck, 'len_shift': -7.0 * tuck, 'ang': 6 * tuck},
            'FR': {'dy': -10.0 * tuck, 'len_shift': -7.0 * tuck, 'ang': -6 * tuck},
            'BL': {'dy': -8.0 * tuck, 'len_shift': -6.0 * tuck},
            'BR': {'dy': -8.0 * tuck, 'len_shift': -6.0 * tuck},
        })
        if 0.14 <= t <= 0.22 or 0.78 <= t <= 0.86:
            p['eye_open'] = 0.0; p['eye_mode'] = 'closed'
        elif 0.3 <= t <= 0.65:
            p['eye_open'] = 1.0
            p['mouth_open'] = 0.0
        p['ear_tilt'] = -3.0 * tuck
    elif action == 'paw':
        raise_amt = interp_keys(t, [(0.0, 0.0), (0.16, 0.0), (0.3, 1.0), (0.62, 1.0), (0.76, 0.85), (0.9, 0.0), (1.0, 0.0)])
        wave = math.sin(t * two_pi * 2.0) * raise_amt
        p['head_tilt'] = -5.0 * raise_amt + 1.5 * wave
        p['head_dx'] = -1.5 * raise_amt
        p['head_dy'] = -1.0 * raise_amt
        p['eye_mode'] = 'happy' if raise_amt > 0.55 else 'open'
        p['eye_open'] = 0.0 if raise_amt > 0.55 else 1.0
        p['tail_sway'] = 5.0 * math.sin(two_pi * t) + 3
        p['tail_lift'] = 4.0 * raise_amt
        p['body_dy'] = -1.5 * raise_amt
        # raise front right (viewer right) paw up beside cheek (bent arm, drawn after head)
        if raise_amt > 0.02:
            px = 229 + 4.5 * wave
            py = 207 - 8.0 * raise_amt + 3.0 * wave
            p['_fg_limbs'] = [{
                'points': [(199, 272), (218 + 2.0 * wave, 244), (px - 4, py + 10)],
                'width': 22,
                'paw': (px, py, 15, 14),
            }]
            p['legs']['FR'].update({'raise': 1.0, 'x': 0, 'dy': 0})
        else:
            p['legs']['FR'].update({'raise': 0.0, 'x': 0, 'dy': 0})
    elif action == 'groom':
        ph = two_pi * t
        r = (1 - math.cos(ph)) / 2.0  # 0 at t=0, 1 at t=.5, 0 at t=1
        p['_sit'] = True
        p['body_sy'] = 1.0 + 0.012 * r
        p['head_tilt'] = 5.5 * r
        p['head_dy'] = 2.0 * r
        p['eye_mode'] = 'happy' if r > 0.45 else 'open'
        p['eye_open'] = 0.0 if r > 0.45 else 1.0
        p['tail_sway'] = 5.0 * math.sin(ph + 0.5)
        # raised front right paw to face/mouth (bent arm with round paw, drawn after head)
        if r > 0.06:
            wob = 2.0 * math.sin(ph * 2) * r
            px = 188 + wob
            py = 214 + 4.0 * (1 - r) - 2.0 * r
            p['_fg_limbs'] = [{
                'points': [(199, 276), (205 + wob * 0.5, 246), (px + 4, py + 12)],
                'width': 21,
                'paw': (px, py, 14.5, 13.5),
            }]
            p['legs']['FR'].update({'raise': 1.0, 'x': 0, 'dy': 0})
        else:
            p['legs']['FR'].update({'raise': 0.0, 'x': 0, 'dy': 0})
    elif action == 'stretch':
        r = math.sin(math.pi * t)
        p['body_sy'] = 1.0 + 0.07 * r
        p['body_sx'] = 1.0 - 0.05 * r
        p['body_dy'] = -1.0 * r
        p['head_dy'] = 9.0 * r
        p['head_tilt'] = 0.0
        p['tail_sway'] = 5.0 * r
        p['tail_lift'] = 12.0 * r
        p['ear_tilt'] = -2.0 * r
        if r > 0.45:
            p['eye_mode'] = 'happy'; p['eye_open'] = 0.0
        else:
            p['eye_open'] = 1.0 - 0.4 * r
        # front paws stretch out forward/down as bent limbs (foreground after body)
        if r > 0.05:
            p['_fg_limbs_body'] = [
                {'points': [(158, 281 + 2 * r), (148 - 5 * r, 294 + 3 * r), (138 - 10 * r, 300 + 2 * r)],
                 'width': 23, 'paw': (136 - 10 * r, 300 + 2 * r, 13.5, 12)},
                {'points': [(194, 281 + 2 * r), (204 + 5 * r, 294 + 3 * r), (214 + 10 * r, 300 + 2 * r)],
                 'width': 23, 'paw': (216 + 10 * r, 300 + 2 * r, 13.5, 12)},
            ]
            p['legs']['FL'].update({'raise': 1.0, 'x': 0, 'dy': 0})
            p['legs']['FR'].update({'raise': 1.0, 'x': 0, 'dy': 0})
        else:
            p['legs']['FL'].update({'raise': 0.0, 'x': 0, 'dy': 0})
            p['legs']['FR'].update({'raise': 0.0, 'x': 0, 'dy': 0})
    elif action == 'drag':
        ph = two_pi * t
        p['body_dy'] = -19.0
        p['body_sy'] = 1.04
        p['head_dy'] = -2.0 + 1.0 * math.sin(ph)
        p['head_tilt'] = 3.5 * math.sin(ph)
        p['tail_mode'] = 'hang'
        p['tail_sway'] = 8.0 * math.sin(ph + 0.6)
        p['tail_lift'] = 0.0
        p['ear_tilt'] = -2.0 + 1.0 * math.sin(ph)
        p['eye_open'] = 1.0
        p['look_y'] = 0.2
        # dangling legs sway
        apply_legs(p, {
            'FL': {'dy': 13.0, 'ang': 7.5 * math.sin(ph), 'len_shift': 1.0},
            'FR': {'dy': 13.0, 'ang': 7.5 * math.sin(ph + 0.6), 'len_shift': 1.0},
            'BL': {'dy': 11.0, 'ang': 6.0 * math.sin(ph + 1.2)},
            'BR': {'dy': 11.0, 'ang': 6.0 * math.sin(ph + 1.8)},
        })
    return p


# ---------------- Action definitions ----------------
ACTIONS = {
    'idle': {'frames': 24, 'cols': 6, 'rows': 4, 'loop': True,
             'durations': [170,160,150,150,150,160,170,180, 180,190,230,150, 150,150,160,170,180,190, 200,220,230,180,160,160]},
    'walk': {'frames': 12, 'cols': 4, 'rows': 3, 'loop': True,
             'durations': [90,100,100,90,100,100,90,100,100,90,100,110]},
    'run': {'frames': 10, 'cols': 5, 'rows': 2, 'loop': True,
            'durations': [70,70,70,70,70,70,70,70,70,70]},
    'sleep': {'frames': 12, 'cols': 4, 'rows': 3, 'loop': True,
              'durations': [260,240,220,220,220,240,280,320,340,320,300,280]},
    'look': {'frames': 12, 'cols': 4, 'rows': 3, 'loop': True,
             'durations': [220,200,180,180,200,220,260,260,240,220,200,200]},
    'sit': {'frames': 12, 'cols': 4, 'rows': 3, 'loop': True,
            'durations': [220,200,200,200,220,240,260,260,240,220,200,200]},
    'jump': {'frames': 14, 'cols': 5, 'rows': 3, 'loop': False, 'fallback': 'idle',
             'durations': [60,70,80,90,100,110,130,150,140,120,90,80,70,70]},
    'paw': {'frames': 10, 'cols': 5, 'rows': 2, 'loop': False, 'fallback': 'idle',
            'durations': [70,80,90,100,110,110,100,90,80,70]},
    'groom': {'frames': 16, 'cols': 4, 'rows': 4, 'loop': True,
              'durations': [150,150,160,160,180,180,200,200, 200,200,180,180,160,160,150,160]},
    'stretch': {'frames': 14, 'cols': 5, 'rows': 3, 'loop': False, 'fallback': 'idle',
                'durations': [120,130,140,160,180,200,220, 220,200,180,160,140,130,120]},
    'drag': {'frames': 8, 'cols': 4, 'rows': 2, 'loop': True,
             'durations': [130,120,120,130,120,120,130,130]},
}

def render_action_frame(action, i):
    n = ACTIONS[action]['frames']
    pose = make_pose(action, i, n)
    if action == 'sleep':
        # sleep: body special + head tilted resting on curled body
        img = render_body_sleep(pose)
        head = render_head(pose)
        # rotate/position sleeping head near left-front of curled body; scale down a bit
        # build head at natural 352 then rotate and scale
        hs = head.resize((int(W * 0.82), int(W * 0.82)), Image.LANCZOS)
        # rotate around its own center (the resized image center corresponds to original (176,176))
        tilt = pose.get('head_tilt', 0.0)
        hs = hs.rotate(-tilt, resample=Image.BICUBIC, center=(int(W * 0.82 * 176 / 352), int(W * 0.82 * 176 / 352)))
        # target head center in final coords: (140, 252 + small breath)
        tx = int(round((140 - 176 * 0.82) * S))
        ty = int(round((244 + 1.5 * math.sin(2 * math.pi * pose.get('t', 0.0)) - 176 * 0.82) * S))
        canvas = Image.new('RGBA', (W, W), (0, 0, 0, 0))
        canvas.alpha_composite(img)
        canvas.alpha_composite(hs, (tx, ty))
        # tiny paws on top of head bottom
        d = ImageDraw.Draw(canvas)
        for cx in (112, 152):
            capsule(d, cx, 290, cx + 2, 308, 24, WHITE, 4.6)
        return canvas
    return compose_frame(pose, mode='stand')


def downsample(hi):
    return hi.resize((FRAME, FRAME), Image.LANCZOS)


def save_preview(frames, action, path, cols=4):
    rows = (len(frames) + cols - 1) // cols
    thumb = 176
    pad = 8
    sheet = Image.new('RGB', (cols * (thumb + pad) + pad, rows * (thumb + pad) + pad), (246, 242, 236))
    for idx, im in enumerate(frames):
        r, c = divmod(idx, cols)
        im_bg = Image.new('RGBA', (thumb, thumb), (255, 252, 246, 255))
        im_bg.alpha_composite(im.resize((thumb, thumb), Image.LANCZOS))
        sheet.paste(im_bg.convert('RGB'), (pad + c * (thumb + pad), pad + r * (thumb + pad)))
    sheet.save(path)
    print('preview', path)


if __name__ == '__main__':
    mode = sys.argv[1] if len(sys.argv) > 1 else 'test'
    here = os.path.dirname(os.path.abspath(__file__))
    out_dir = os.path.normpath(os.path.join(here, '..', '..', 'src', 'pet2d', 'assets', 'calico-cat'))
    preview_dir = os.environ.get('CALICO_PREVIEW_DIR', '/tmp/calico-preview')
    os.makedirs(preview_dir, exist_ok=True)
    if mode == 'test':
        for action in ('idle', 'sit', 'sleep', 'walk', 'run', 'jump', 'paw', 'groom', 'stretch', 'drag', 'look'):
            n = ACTIONS[action]['frames']
            if action in ('walk', 'run', 'jump', 'paw', 'stretch', 'drag'):
                idxs = list(range(0, n, max(1, n // 8)))[:8]
            elif action == 'groom':
                idxs = [0, 2, 4, 6, 8, 10, 12, 14]
            else:
                idxs = list(range(0, n, max(1, n // 8)))[:8]
            frames = []
            for i in idxs:
                hi = render_action_frame(action, i)
                frames.append(downsample(hi))
            save_preview(frames, action, os.path.join(preview_dir, f'{action}.png'), cols=4)
        print('test previews done')
    else:
        os.makedirs(out_dir, exist_ok=True)
        manifest = {
            'version': 1,
            'id': 'calico-cat',
            'displayName': '三花小猫',
            'description': '基于用户 2026-12-16 参考图制作的 Q 版三花小猫 2D 桌宠素材；白底 + 黑/橙金斑块、大圆深色眼、粉鼻、粗圆角深棕描边、短粗腿与橙/深环纹卷尾；纯 Canvas 2D 透明帧。',
            'source': 'frontend/src/pet2d/assets/calico-cat（依据用户参考图制作）',
            'license': 'Workbench Original Asset（依据用户授权参考图制作）',
            'frameSize': [FRAME, FRAME],
            'defaultFacing': 'right',
            'aliases': {
                'click': 'paw', 'touch': 'paw', 'think': 'look',
                'pounce': 'jump', 'puff': 'idle', 'thrown': 'jump', 'crouch': 'sleep'
            },
            'clips': {}
        }
        total_bytes = 0
        for action, meta in ACTIONS.items():
            n = meta['frames']; cols = meta['cols']; rows = meta['rows']
            frames = []
            for i in range(n):
                hi = render_action_frame(action, i)
                frames.append(downsample(hi))
            sheet = Image.new('RGBA', (cols * FRAME, rows * FRAME), (0, 0, 0, 0))
            for i, im in enumerate(frames):
                r, c = divmod(i, cols)
                sheet.alpha_composite(im, (c * FRAME, r * FRAME))
            path = os.path.join(out_dir, f'{action}.webp')
            sheet.save(path, 'WEBP', lossless=True, method=6, quality=100)
            b = os.path.getsize(path)
            total_bytes += b
            dur = meta['durations']
            clip = {
                'file': f'{action}.webp',
                'frames': n,
                'cols': cols,
                'rows': rows,
                'durations': dur,
                'loop': meta['loop'],
                'fallback': meta.get('fallback'),
                'bytes': b,
            }
            if clip['fallback'] is None:
                clip.pop('fallback')
            manifest['clips'][action] = clip
            # preview contact sheet from final frames
            save_preview(frames, action, os.path.join(preview_dir, f'final-{action}.png'), cols=min(6, n) if n > 8 else min(5, n))
            print(action, 'frames', n, 'bytes', b, 'durSum', sum(dur))
        manifest['totalBytes'] = total_bytes
        path = os.path.join(out_dir, 'manifest.json')
        json.dump(manifest, open(path, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('manifest', path, 'totalBytes', total_bytes)
