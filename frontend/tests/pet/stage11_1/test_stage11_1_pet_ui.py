#!/usr/bin/env python3
"""Stage 11.1 桌宠 UI 重设计真实浏览器验证（Vite + 无头 Chrome CDP）。

测试目标（详见 DEL-036 V3 测试计划）：
- TC-001 桌宠/Canvas/视觉副本/阴影 64px 比例与层叠、源码无旧硬编码
- TC-002 拖拽/resize 边界与旧 44px 坐标 clamp
- TC-003 气泡短/中/长文案动态宽高、窄视口 max-width 分支
- TC-004 左右边缘收拢与箭头对准桌宠
- TC-005 顶部空间不足翻转（height > 64px）
- TC-006 菜单/设置/入口样式、token 合规与滚动/层级
- TC-007 焦点可见、常驻 live region、reduced-motion
- TC-008 交互与既有选择器回归
不安装依赖；缺少 Node/Vite/Chrome/websockets 时明确失败退出。
"""

from __future__ import annotations

import argparse
import asyncio
import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

import websockets

REPO = Path(__file__).resolve().parents[4]
FRONTEND = REPO / "frontend"
PET_FILE = FRONTEND / "src" / "components" / "pet" / "PetLayer.vue"

MOCK = r"""
(() => {
  try {
    if (!localStorage.getItem('workbench_auth_token')) localStorage.setItem('workbench_auth_token','test-token');
    if (!localStorage.getItem('workbench-current-user')) localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    if (!localStorage.getItem('workbench-current-org')) localStorage.setItem('workbench-current-org','1');
    if (!localStorage.getItem('wb-pet-settings')) localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:false, muted:false, character:'guga', aiEnabled:false, visualPlayfulnessIntensity:'low'}));
    if (!localStorage.getItem('wb-pet-feature-flags')) localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false,businessEvents:false,behaviorPolicy:false,businessReminders:false,uiWorldGeometry:false,uiWorldMove:false,visualPlayfulness:false}}));
    if (!localStorage.getItem('wb-pet-position')) localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:480, y:360}));
  } catch (e) {}
  window.__unhandled = [];
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  if (window.fetch && !window.fetch.__stage11Mocked) {
    const origFetch = window.fetch.bind(window);
    const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
    const mocked = async (input, init) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      if (url.startsWith('/api/userinfo')) return json({ user: { userId: 1, userName: 'tester', nickname: 'Tester', mobile: '', email: 'tester@example.com', isPlatformAdmin: true }, orgs: [{ orgId: 1, orgName: 'Test Org', role: 'owner', status: 'active', features: ['file','share','todo','admin'] }], currentOrgId: 1, role: 'admin', features: ['file','share','todo','admin'] });
      if (url.startsWith('/api/tree')) return json({ path: '', dirs: [], files: [] });
      if (url.startsWith('/api/tasks/revision')) return json({ revision: 0 });
      if (url.startsWith('/api/tasks')) return json({ orgs: {}, revision: 0 });
      if (url.startsWith('/api/share/')) return json({ resourcePath: '/', resourceType: 'dir', accessCount: 1, maxAccessCount: 0, expiresAt: '', effectiveAt: '', hasPassword: false, remark: '', isDir: true, path: '/', currentPath: '/', dirs: [], files: [] });
      if (url.startsWith('/api/')) return json({});
      return origFetch(input, init);
    };
    mocked.__stage11Mocked = true;
    window.fetch = mocked;
  }
})();
"""

DEFAULT_SETTINGS = {"enabled": True, "roam": False, "muted": False, "character": "guga", "aiEnabled": False, "visualPlayfulnessIntensity": "low"}
DEFAULT_FLAGS = {"version": 1, "flags": {"activity": False, "businessEvents": False, "behaviorPolicy": False, "businessReminders": False, "uiWorldGeometry": False, "uiWorldMove": False, "visualPlayfulness": False}}

SNAP_SPEECH = r"""(() => {
  const el = document.querySelector('.pet-speech');
  const pet = document.querySelector('.pet');
  if (!el || !pet) return { exists: !!el, petExists: !!pet };
  const r = el.getBoundingClientRect();
  const pr = pet.getBoundingClientRect();
  const cs = getComputedStyle(el);
  const af = getComputedStyle(el, '::after');
  return {
    exists: true, text: el.textContent, innerWidth: window.innerWidth, innerHeight: window.innerHeight,
    rect: { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height },
    pet: { left: pr.left, top: pr.top, right: pr.right, bottom: pr.bottom, width: pr.width, height: pr.height },
    shiftX: parseFloat(cs.getPropertyValue('--pet-speech-shift-x') || '0') || 0,
    arrowX: parseFloat(cs.getPropertyValue('--pet-speech-arrow-x') || '0') || 0,
    fontSize: cs.fontSize, lineHeight: cs.lineHeight, paddingTop: cs.paddingTop, paddingLeft: cs.paddingLeft,
    maxWidth: cs.maxWidth, animationName: cs.animationName, ariaHidden: el.getAttribute('aria-hidden'),
    below: el.classList.contains('is-below'),
    scrollWidth: el.scrollWidth, clientWidth: el.clientWidth,
    arrow: { borderTopStyle: af.borderTopStyle, borderLeftStyle: af.borderLeftStyle, borderRightStyle: af.borderRightStyle, borderBottomStyle: af.borderBottomStyle, left: af.left, top: af.top },
  };
})()"""


def free_port() -> int:
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
    s.close()
    return port


def wait_http(url: str, timeout: float = 30.0) -> None:
    deadline = time.time() + timeout
    last = None
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=1) as r:
                if r.status < 500:
                    return
        except Exception as e:  # noqa: BLE001
            last = e
        time.sleep(0.2)
    raise RuntimeError(f"wait_http failed for {url}: {last}")


def find_chrome() -> str:
    for p in (os.environ.get("PET_TEST_CHROME"), "/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser"):
        if p and Path(p).exists():
            return p
    found = shutil.which("google-chrome") or shutil.which("chromium")
    if not found:
        raise RuntimeError("Chrome/Chromium not found")
    return found


async def run(base: str, cdp_port: int) -> int:
    checks = []

    def check(name, ok, detail=None):
        checks.append({"name": name, "ok": bool(ok), "detail": detail if detail is not None else {}})
        print(("PASS " if ok else "FAIL ") + name + ("" if ok else " :: " + json.dumps(detail, ensure_ascii=False)[:1200]))

    errors = []
    exceptions = []
    pages = [x for x in json.load(urllib.request.urlopen(f"http://127.0.0.1:{cdp_port}/json")) if x["type"] == "page"]
    async with websockets.connect(pages[0]["webSocketDebuggerUrl"], max_size=60 * 1024 * 1024) as ws:
        seq = 0

        async def cmd(method, params=None):
            nonlocal seq
            seq += 1
            mid = seq
            await ws.send(json.dumps({"id": mid, "method": method, "params": params or {}}))
            while True:
                msg = json.loads(await ws.recv())
                if msg.get("method") == "Runtime.exceptionThrown":
                    e = msg["params"]["exceptionDetails"]
                    exceptions.append(str(e.get("exception", {}).get("description") or e.get("text"))[:400])
                if msg.get("method") == "Runtime.consoleAPICalled":
                    if msg["params"].get("type") == "error":
                        vals = [a.get("value") or a.get("description", "") for a in msg["params"].get("args", [])]
                        errors.append(" ".join(map(str, vals))[:400])
                if msg.get("id") == mid:
                    return msg.get("result", {})

        async def ev(expr):
            r = await cmd("Runtime.evaluate", {"expression": expr, "returnByValue": True, "awaitPromise": True})
            if "exceptionDetails" in r:
                return {"__exception__": str(r["exceptionDetails"])[:800]}
            return r.get("result", {}).get("value")

        async def wait_expr(expr, timeout=15.0, interval=0.1):
            deadline = asyncio.get_event_loop().time() + timeout
            last = None
            while asyncio.get_event_loop().time() < deadline:
                last = await ev(expr)
                if last:
                    return last
                await asyncio.sleep(interval)
            return last

        async def set_metrics(width=1280, height=900):
            await cmd("Emulation.setDeviceMetricsOverride", {"width": width, "height": height, "deviceScaleFactor": 1, "mobile": False})
            await asyncio.sleep(0.08)

        async def set_storage(settings=None, position=None, flags=None):
            s = DEFAULT_SETTINGS if settings is None else settings
            p = {"version": 1, "x": 480, "y": 360} if position is None else position
            f = DEFAULT_FLAGS if flags is None else flags
            return await ev(f"""(() => {{
              localStorage.setItem('workbench_auth_token','test-token');
              localStorage.setItem('workbench-current-user', JSON.stringify({{userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}}));
              localStorage.setItem('workbench-current-org','1');
              localStorage.setItem('wb-pet-settings', JSON.stringify({json.dumps(s)}));
              localStorage.setItem('wb-pet-position', JSON.stringify({json.dumps(p)}));
              localStorage.setItem('wb-pet-feature-flags', JSON.stringify({json.dumps(f)}));
              return true;
            }})()""")

        async def reload(settings=None, position=None, flags=None, expect_launcher=False):
            await set_storage(settings, position, flags)
            ok = False
            for attempt in range(2):
                await cmd("Page.navigate", {"url": base + "/"})
                await asyncio.sleep(0.15)
                if expect_launcher:
                    ok = await wait_expr("(()=>!!document.querySelector('.pet-launcher'))()", timeout=15.0)
                else:
                    ok = await wait_expr("(()=>{const p=document.querySelector('.pet');return !!(p&&p.getAttribute('data-ready')==='true')})()", timeout=15.0)
                if ok:
                    break
                await asyncio.sleep(0.2)
            await asyncio.sleep(0.2)
            return bool(ok)

        async def trigger_speech():
            return await ev("""(() => {
              const pet = document.querySelector('.pet');
              if (!pet) return false;
              pet.focus();
              pet.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
              return true;
            })()""")

        async def inject_text_and_resize(text):
            return await ev(f"""(() => {{
              const el = document.querySelector('.pet-speech');
              if (!el) return false;
              el.textContent = {json.dumps(text, ensure_ascii=False)};
              window.dispatchEvent(new Event('resize'));
              return true;
            }})()""")

        async def snap():
            return await ev(SNAP_SPEECH)

        async def keyboard_modality():
            # Chrome sets :focus-visible for programmatic focus only after keyboard modality;
            # dispatch a real Tab key event via CDP (recorded in test report).
            for t in ("keyDown", "keyUp"):
                await cmd("Input.dispatchKeyEvent", {"type": t, "key": "Tab", "code": "Tab", "windowsVirtualKeyCode": 9, "nativeVirtualKeyCode": 9})
            await asyncio.sleep(0.05)

        await cmd("Runtime.enable")
        await cmd("Page.enable")
        await cmd("Page.addScriptToEvaluateOnNewDocument", {"source": MOCK})
        await set_metrics(1280, 900)

        # ---------- TC-001 比例、尺寸、层级与静态检查 ----------
        src = PET_FILE.read_text(encoding="utf-8")
        static_ok = (
            "const PET_SIZE = 64" in src
            and "const PET_W = PET_SIZE" in src
            and "const PET_H = PET_SIZE" in src
            and ':size="44"' not in src
            and "width: 44px" not in src
            and "height: 45.5px" not in src
            and "window.innerWidth - 68" not in src
            and "align-left" not in src and "align-right" not in src
            and src.count("visualCopyMaxX()") >= 3
        )
        check("TC-001 static: unified 64px source and no old 44/45.5/68 hardcodes", static_ok, {"visualCopyMaxX_count": src.count("visualCopyMaxX()")})
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        proportions = await ev("""(() => {
          const pet = document.querySelector('.pet');
          const canvas = pet && pet.querySelector('.pet-canvas');
          const shadow = pet && pet.querySelector('.pet-shadow');
          const layer = document.querySelector('.pet-layer');
          if (!pet || !canvas || !shadow) return { exists: false };
          const pr = pet.getBoundingClientRect(), cr = canvas.getBoundingClientRect(), sr = shadow.getBoundingClientRect();
          return { exists: true, pet: { w: pr.width, h: pr.height }, canvas: { w: cr.width, h: cr.height }, shadow: { w: sr.width, h: sr.height }, petZ: getComputedStyle(pet).zIndex, petPointer: getComputedStyle(pet).pointerEvents, layerPointer: getComputedStyle(layer).pointerEvents };
        })()""")
        check("TC-001 pet/canvas 64px, shadow ~32x6, pointer layering", bool(proportions.get("exists")) and abs(proportions["pet"]["w"] - 64) <= 0.5 and abs(proportions["pet"]["h"] - 64) <= 0.5 and abs(proportions["canvas"]["w"] - 64) <= 0.5 and abs(proportions["canvas"]["h"] - 64) <= 0.5 and abs(proportions["shadow"]["w"] - 32) <= 0.6 and abs(proportions["shadow"]["h"] - 6) <= 0.6 and proportions["petPointer"] == "auto" and proportions["layerPointer"] == "none" and proportions["petZ"] == "2", proportions)

        # visual copy trigger (low intensity, roam must be true per canPlayVisualPlayfulness)
        ready = await reload(settings={**DEFAULT_SETTINGS, "roam": True, "muted": True}, position={"version": 1, "x": 480, "y": 360})
        copy_info = await ev("""(async () => {
          try {
            if (window.__petRuntime) window.__petRuntime.setFeatureFlag('visualPlayfulness', true);
            await new Promise((r) => setTimeout(r, 80));
            const pet = document.querySelector('.pet');
            const r = pet.getBoundingClientRect();
            const opts = { bubbles: true, cancelable: true, clientX: r.x + 20, clientY: r.y + 20, pointerId: 1, button: 0, pointerType: 'mouse' };
            pet.dispatchEvent(new PointerEvent('pointerdown', opts));
            pet.dispatchEvent(new PointerEvent('pointerup', opts));
            pet.dispatchEvent(new PointerEvent('pointerdown', opts));
            pet.dispatchEvent(new PointerEvent('pointerup', opts));
            await new Promise((res) => setTimeout(res, 120));
            const copy = document.querySelector('.pet-visual-copy');
            const canvas = copy && copy.querySelector('canvas');
            if (!copy || !canvas) return { exists: false, flag: window.__petRuntime ? window.__petRuntime.getFeatureFlags().visualPlayfulness : null };
            const cr = copy.getBoundingClientRect(), canr = canvas.getBoundingClientRect();
            return { exists: true, w: cr.width, h: cr.height, canvasW: canr.width, canvasH: canr.height, pointer: getComputedStyle(copy).pointerEvents, z: getComputedStyle(copy).zIndex, flag: window.__petRuntime ? window.__petRuntime.getFeatureFlags().visualPlayfulness : null };
          } catch (e) { return { error: String(e) }; }
        })()""")
        check("TC-001 visual copy 64px, pointer-events none, z-index below pet", bool(copy_info.get("exists")) and abs(copy_info.get("w", 0) - 64) <= 0.5 and abs(copy_info.get("h", 0) - 64) <= 0.5 and abs(copy_info.get("canvasW", 0) - 64) <= 0.5 and abs(copy_info.get("canvasH", 0) - 64) <= 0.5 and copy_info.get("pointer") == "none" and copy_info.get("z") == "1", copy_info)

        # ---------- TC-002 边界与旧位置 clamp ----------
        # legacy x=innerWidth-54 should clamp to innerWidth-74 (new max)
        legacy_x = await ev("(() => window.innerWidth - 54)()")
        ready = await reload(position={"version": 1, "x": legacy_x, "y": 320})
        legacy = await ev("""(() => {
          const r = document.querySelector('.pet').getBoundingClientRect();
          return { left: r.left, right: r.right, innerWidth: window.innerWidth, saved: localStorage.getItem('wb-pet-position') };
        })()""")
        check("TC-002 legacy 44px right-edge position clamps to new 64px bounds", ready and legacy["right"] <= legacy["innerWidth"] - 10 + 1 and legacy["right"] >= legacy["innerWidth"] - 10 - 2, legacy)

        # drag left beyond edge then resize clamps
        dragged = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          const down = { bubbles: true, cancelable: true, button: 0, pointerId: 3, pointerType: 'mouse', clientX: r.x + 32, clientY: r.y + 32 };
          pet.dispatchEvent(new PointerEvent('pointerdown', down));
          pet.dispatchEvent(new PointerEvent('pointermove', { ...down, clientX: -5, clientY: r.y + 32 }));
          pet.dispatchEvent(new PointerEvent('pointerup', { ...down, clientX: -5, clientY: r.y + 32 }));
          await new Promise((res) => setTimeout(res, 60));
          window.dispatchEvent(new Event('resize'));
          await new Promise((res) => setTimeout(res, 120));
          const nr = pet.getBoundingClientRect();
          return { left: nr.left, right: nr.right, top: nr.top, bottom: nr.bottom, innerWidth: window.innerWidth, innerHeight: window.innerHeight };
        })()""")
        check("TC-002 drag beyond edge then resize clamps inside safe bounds", dragged["left"] >= 10 - 1 and dragged["right"] <= dragged["innerWidth"] - 10 + 1 and dragged["top"] >= 84 - 1 and dragged["bottom"] <= dragged["innerHeight"] - 10 + 1, dragged)

        # ---------- TC-003 气泡动态宽度、高度、窄视口 ----------
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        assert await trigger_speech()
        await asyncio.sleep(0.08)
        medium = await snap()
        assert await inject_text_and_resize("喵！")
        await asyncio.sleep(0.08)
        short = await snap()
        long_text = "这是用于验证气泡自动换行与高度增长的超长中文测试文案。" * 3
        assert await inject_text_and_resize(long_text)
        await asyncio.sleep(0.08)
        longb = await snap()
        max_expected = min(280.0, longb.get("innerWidth", 0) - 32.0)
        check("TC-003 medium bubble not fixed 56px narrow & 13px typography", bool(medium.get("exists")) and medium["rect"]["width"] > 56 and medium["rect"]["width"] >= 150 and medium["fontSize"] == "13px" and medium["paddingTop"] == "8px" and medium["paddingLeft"] == "12px" and medium["ariaHidden"] == "true" and medium["lineHeight"] not in ("", "normal"), {"medium": medium, "short": short, "long": longb})
        check("TC-003 short text compact, long text expands to max and wraps", bool(short.get("exists")) and bool(longb.get("exists")) and short["rect"]["width"] < medium["rect"]["width"] and longb["rect"]["width"] <= max_expected + 1.5 and longb["rect"]["width"] >= min(280.0, longb.get("innerWidth", 0) - 32.0) - 2.0 and longb["rect"]["height"] > medium["rect"]["height"] + 10 and longb["scrollWidth"] <= longb["clientWidth"] + 1, {"short": short, "medium": medium, "long": longb, "max_expected": max_expected})

        # narrow viewport branch: keep desktop route mounted, then emulate narrow viewport
        # (reloading at <=900px redirects to mobile /m where PetLayer is not rendered)
        await set_metrics(1280, 900)
        await reload(position={"version": 1, "x": 480, "y": 360})
        await set_metrics(280, 700)
        await asyncio.sleep(0.25)
        assert await trigger_speech()
        await asyncio.sleep(0.08)
        assert await inject_text_and_resize(long_text)
        await asyncio.sleep(0.08)
        narrow = await snap()
        narrow_expected = narrow.get("innerWidth", 0) - 32.0
        check("TC-003 narrow viewport (<312px) uses innerWidth-32 max-width and stays within 12px margins", bool(narrow.get("exists")) and narrow["innerWidth"] < 312 and narrow["rect"]["width"] <= narrow_expected + 1.5 and narrow["rect"]["width"] >= narrow_expected - 2.0 and narrow["rect"]["left"] >= 12 - 1 and narrow["rect"]["right"] <= narrow["innerWidth"] - 12 + 1, {"narrow": narrow, "expected": narrow_expected})
        await set_metrics(1280, 900)
        await asyncio.sleep(0.2)

        # ---------- TC-004 左右边缘收拢与箭头 ----------
        for side, x_val in (("left", 10), ("right", 1280 - 64 - 10)):
            ready = await reload(position={"version": 1, "x": x_val, "y": 320})
            assert await trigger_speech()
            await asyncio.sleep(0.08)
            s = await snap()
            pet_center = s["pet"]["left"] + s["pet"]["width"] / 2
            # pseudo 'left' is relative to padding box; arrow center ≈ bubble.left + 1(border) + arrowX
            arrow_center = s["rect"]["left"] + 1 + s["arrowX"]
            ok = (
                bool(s.get("exists"))
                and s["rect"]["left"] >= 12 - 1 and s["rect"]["right"] <= s["innerWidth"] - 12 + 1
                and (s["shiftX"] > 0 if side == "left" else s["shiftX"] < 0)
                and abs(arrow_center - pet_center) <= 1.5
                and 20 - 0.5 <= s["arrowX"] <= max(20.0, s["rect"]["width"] - 2 - 20) + 0.5
            )
            check(f"TC-004 {side} edge clamp & arrow aligned to pet center", ok, {"side": side, "snapshot": s, "pet_center": pet_center, "arrow_center": arrow_center})

        # ---------- TC-005 顶部翻转 ----------
        ready = await reload(position={"version": 1, "x": 600, "y": 84})
        assert await trigger_speech()
        await asyncio.sleep(0.08)
        assert await inject_text_and_resize(long_text)
        await asyncio.sleep(0.08)
        top = await snap()
        flip_ok = bool(top.get("exists")) and top.get("below") is True and top["rect"]["height"] > 64 and top["rect"]["top"] >= top["pet"]["bottom"] + 8 - 1.5 and top["rect"]["bottom"] <= top["innerHeight"] - 12 + 1.5 and top["arrow"]["borderTopStyle"] == "solid" and top["arrow"]["borderLeftStyle"] == "solid" and top["arrow"]["borderRightStyle"] == "none" and top["arrow"]["borderBottomStyle"] == "none"
        check("TC-005 top insufficient space flips bubble below pet", flip_ok, top)
        ready = await reload(position={"version": 1, "x": 600, "y": 400})
        assert await trigger_speech()
        await asyncio.sleep(0.08)
        middle = await snap()
        above_ok = bool(middle.get("exists")) and middle.get("below") is False and middle["rect"]["bottom"] <= middle["pet"]["top"] - 8 + 1.5 and middle["rect"]["top"] >= 12 - 1
        check("TC-005 middle position keeps bubble above pet", above_ok, middle)

        # ---------- TC-006 菜单/设置/入口样式与层叠 ----------
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        menu_info = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 32, clientY: r.y + 32 }));
          await new Promise((res) => setTimeout(res, 40));
          const menu = document.querySelector('.pet-menu');
          const btn = menu && menu.querySelector('button');
          const mr = menu ? menu.getBoundingClientRect() : null;
          const bcs = btn ? getComputedStyle(btn) : null;
          return { exists: !!menu, minWidth: menu ? getComputedStyle(menu).minWidth : null, overflowY: menu ? getComputedStyle(menu).overflowY : null, height: mr ? mr.height : 0, font: bcs ? bcs.fontSize : null, padTop: bcs ? bcs.paddingTop : null, padLeft: bcs ? bcs.paddingLeft : null, minHeight: bcs ? bcs.minHeight : null };
        })()""")
        check("TC-006 menu 13px token padding 4x8, min-width>=172 and readable", bool(menu_info.get("exists")) and menu_info.get("font") == "13px" and menu_info.get("padTop") == "4px" and menu_info.get("padLeft") == "8px" and menu_info.get("minHeight") == "30px" and menu_info.get("minWidth") in ("172px",) and menu_info.get("overflowY") == "auto", menu_info)

        settings_info = await ev("""(async () => {
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find((b) => (b.textContent || '').trim() === '设置');
          if (!btn) return { error: 'no-settings-button' };
          btn.click();
          await new Promise((res) => setTimeout(res, 120));
          const title = document.querySelector('.pet-settings-group-title');
          const note = document.querySelector('.pet-settings-group-note');
          const bottom = document.querySelector('.pet-note');
          return { exists: !!title, titleSize: title ? getComputedStyle(title).fontSize : null, noteSize: note ? getComputedStyle(note).fontSize : null, bottomSize: bottom ? getComputedStyle(bottom).fontSize : null };
        })()""")
        check("TC-006 settings group title 13px, note/bottom note 12px", settings_info.get("titleSize") == "13px" and settings_info.get("noteSize") == "12px" and settings_info.get("bottomSize") == "12px", settings_info)

        # menu max-height/scroll on short viewport
        await set_metrics(1000, 320)
        ready = await reload(position={"version": 1, "x": 400, "y": 150})
        short_menu = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 32, clientY: r.y + 32 }));
          await new Promise((res) => setTimeout(res, 50));
          const menu = document.querySelector('.pet-menu');
          if (!menu) return { exists: false };
          const mr = menu.getBoundingClientRect();
          return { exists: true, height: mr.height, maxHeight: getComputedStyle(menu).maxHeight, overflowY: getComputedStyle(menu).overflowY, scrollable: menu.scrollHeight > menu.clientHeight, innerHeight: window.innerHeight };
        })()""")
        check("TC-006 short viewport constrains menu height and enables scroll", bool(short_menu.get("exists")) and short_menu["height"] <= short_menu["innerHeight"] - 16 + 1.5 and short_menu["overflowY"] == "auto" and short_menu.get("scrollable") is True, short_menu)
        await set_metrics(1280, 900)

        # launcher and focus + dock avoidance
        ready = await reload(settings={**DEFAULT_SETTINGS, "enabled": False}, expect_launcher=True)
        launcher = await ev("""(() => {
          const b = document.querySelector('.pet-launcher');
          const dock = document.querySelector('#fab-dock');
          if (!b) return { exists: false };
          const br = b.getBoundingClientRect();
          const dr = dock ? dock.getBoundingClientRect() : null;
          const cs = getComputedStyle(b);
          return { exists: true, font: cs.fontSize, bottom: cs.bottom, right: cs.right, rect: { left: br.left, right: br.right, top: br.top, bottom: br.bottom }, dock: dr ? { left: dr.left, right: dr.right, top: dr.top, bottom: dr.bottom } : null };
        })()""")
        check("TC-006 launcher 13px keeps existing position/avoidance, no overlap with #fab-dock", bool(launcher.get("exists")) and launcher.get("font") == "13px" and launcher.get("bottom") == "16px" and (launcher.get("dock") is None or launcher["rect"]["right"] <= launcher["dock"]["left"] + 1), launcher)

        # ---------- TC-007 焦点/live region/reduced-motion ----------
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        await keyboard_modality()
        live = await ev("""(() => {
          const live = document.querySelector('.pet-live-region');
          const pet = document.querySelector('.pet');
          pet.focus();
          return { liveExists: !!live, role: live ? live.getAttribute('role') : null, ariaLive: live ? live.getAttribute('aria-live') : null, ariaAtomic: live ? live.getAttribute('aria-atomic') : null, text: live ? live.textContent : null, petFocusVisible: pet.matches(':focus-visible'), outline: getComputedStyle(pet).outlineStyle, outlineOffset: getComputedStyle(pet).outlineOffset, outlineWidth: getComputedStyle(pet).outlineWidth };
        })()""")
        check("TC-007 persistent live region exists and pet focus-visible outline", bool(live.get("liveExists")) and live.get("role") == "status" and live.get("ariaLive") == "polite" and live.get("ariaAtomic") == "true" and live.get("petFocusVisible") is True and live.get("outline") != "none" and live.get("outlineOffset") != "0px", live)
        await trigger_speech()
        await asyncio.sleep(0.08)
        live_after = await ev("""(() => {
          const live = document.querySelector('.pet-live-region');
          const speech = document.querySelector('.pet-speech');
          return { liveText: live ? live.textContent : null, speechText: speech ? speech.textContent : null, speechAriaHidden: speech ? speech.getAttribute('aria-hidden') : null, speechPointer: speech ? getComputedStyle(speech).pointerEvents : null };
        })()""")
        check("TC-007 live region text follows showSpeech; visual bubble aria-hidden & pointer-events none", live_after.get("liveText") and live_after.get("liveText") == live_after.get("speechText") and live_after.get("speechAriaHidden") == "true" and live_after.get("speechPointer") == "none", live_after)
        # wait for 3200ms speech timeout -> live region cleared (N-05)
        await asyncio.sleep(3.35)
        live_cleared = await ev("(() => { const live = document.querySelector('.pet-live-region'); const s = document.querySelector('.pet-speech'); return { liveText: live ? live.textContent : null, speechGone: !s }; })()")
        check("TC-007 live region cleared after speech timeout", live_cleared.get("liveText") == "" and live_cleared.get("speechGone") is True, live_cleared)

        # menu button focus-visible
        await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 32, clientY: r.y + 32 }));
          return true;
        })()""")
        await asyncio.sleep(0.05)
        await keyboard_modality()
        menu_focus = await ev("""(async () => {
          const btn = document.querySelector('.pet-menu button');
          if (!btn) return { error: 'no-menu-button' };
          btn.focus();
          await new Promise((res) => setTimeout(res, 20));
          const cs = getComputedStyle(btn);
          return { focusVisible: btn.matches(':focus-visible'), boxShadow: cs.boxShadow, outline: cs.outlineStyle };
        })()""")
        check("TC-007 menu button focus-visible style", bool(menu_focus.get("focusVisible")) and menu_focus.get("boxShadow") not in ("none", ""), menu_focus)

        # reduced motion -> speech animation none (reload fresh to avoid busy from prior touch)
        await cmd("Emulation.setEmulatedMedia", {"features": [{"name": "prefers-reduced-motion", "value": "reduce"}]})
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        await asyncio.sleep(0.1)
        assert await trigger_speech()
        await asyncio.sleep(0.08)
        rm = await snap()
        check("TC-007 prefers-reduced-motion disables speech animation", bool(rm.get("exists")) and rm.get("animationName") == "none", rm)
        await cmd("Emulation.setEmulatedMedia", {"features": []})

        # ---------- TC-008 交互与既有选择器回归 ----------
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        single_info = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          const opts = { bubbles: true, cancelable: true, button: 0, pointerId: 5, pointerType: 'mouse', clientX: r.x + 20, clientY: r.y + 20 };
          pet.dispatchEvent(new PointerEvent('pointerdown', opts));
          pet.dispatchEvent(new PointerEvent('pointerup', opts));
          await new Promise((res) => setTimeout(res, 350));
          const speechAfterClick = document.querySelector('.pet-speech');
          return { speechShown: !!speechAfterClick, speechPointer: speechAfterClick ? getComputedStyle(speechAfterClick).pointerEvents : null, unhandled: window.__unhandled || [] };
        })()""")
        check("TC-008 single click shows non-blocking speech bubble", single_info.get("speechShown") is True and single_info.get("speechPointer") == "none" and not single_info.get("unhandled"), single_info)
        # reload fresh so busy/mood from single-click touch() cannot mask double-click result
        ready = await reload(position={"version": 1, "x": 480, "y": 360})
        double_info = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const initialMood = pet.getAttribute('data-mood');
          const initialBusyState = pet.getAttribute('data-state');
          const r = pet.getBoundingClientRect();
          const opts = { bubbles: true, cancelable: true, button: 0, pointerId: 6, pointerType: 'mouse', clientX: r.x + 20, clientY: r.y + 20 };
          pet.dispatchEvent(new PointerEvent('pointerdown', opts));
          pet.dispatchEvent(new PointerEvent('pointerup', opts));
          pet.dispatchEvent(new PointerEvent('pointerdown', opts));
          pet.dispatchEvent(new PointerEvent('pointerup', opts));
          await new Promise((res) => setTimeout(res, 80));
          return { initialMood, initialBusyState, moodAfterDouble: pet.getAttribute('data-mood'), stateAfterDouble: pet.getAttribute('data-state'), speechText: document.querySelector('.pet-speech')?.textContent || null };
        })()""")
        check("TC-008 fresh double-click enters jump/happy (isolated from single-click touch)", double_info.get("initialMood") == "neutral" and double_info.get("moodAfterDouble") == "happy" and double_info.get("stateAfterDouble") == "jump", double_info)
        menu_info2 = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const pr = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: pr.x + 32, clientY: pr.y + 32 }));
          await new Promise((res) => setTimeout(res, 40));
          const menuOpen = !!document.querySelector('.pet-menu');
          const closeBtn = Array.from(document.querySelectorAll('.pet-menu button')).find((b) => (b.textContent || '').trim() === '关闭宠物');
          if (closeBtn) closeBtn.click();
          await new Promise((res) => setTimeout(res, 80));
          return { menuOpen, launcherAfterClose: !!document.querySelector('.pet-launcher'), petAfterClose: !!document.querySelector('.pet'), unhandled: window.__unhandled || [] };
        })()""")
        check("TC-008 context menu open and close-pet switches to launcher", menu_info2.get("menuOpen") is True and menu_info2.get("launcherAfterClose") is True and not menu_info2.get("petAfterClose") and not menu_info2.get("unhandled"), menu_info2)
        # muted -> no speech
        ready = await reload(settings={**DEFAULT_SETTINGS, "muted": True}, position={"version": 1, "x": 480, "y": 360})
        await trigger_speech()
        await asyncio.sleep(0.1)
        muted_check = await ev("(()=>{const pet=document.querySelector('.pet');return {speech:!!document.querySelector('.pet-speech'), speechShownAttr: pet?pet.getAttribute('data-state'):null}})()")
        check("TC-008 muted suppresses speech bubble", not muted_check.get("speech"), muted_check)

        # console errors / exceptions
        unhandled = await ev("(() => window.__unhandled || [])()")
        check("TC-009 no uncaught exceptions / console errors / unhandled rejections", len(exceptions) == 0 and len(errors) == 0 and not unhandled, {"exceptions": exceptions[:8], "errors": errors[:8], "unhandled": unhandled[:8] if isinstance(unhandled, list) else unhandled})

    passed = all(c["ok"] for c in checks) and len(checks) > 0
    result = {"ok": passed, "total": len(checks), "failed": sum(1 for c in checks if not c["ok"]), "checks": checks, "console_errors": errors[:8], "exceptions": exceptions[:8]}
    print("RESULT", "PASS" if passed else "FAIL", f"total={len(checks)} failed={result['failed']}")
    if os.environ.get("PET_TEST_RESULT_DIR"):
        Path(os.environ["PET_TEST_RESULT_DIR"]).mkdir(parents=True, exist_ok=True)
        (Path(os.environ["PET_TEST_RESULT_DIR"]) / "stage11_1_pet_ui_result.json").write_text(json.dumps(result, ensure_ascii=False, indent=2), encoding="utf-8")
    return 0 if passed else 1


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default=None, help="existing Vite base URL; if omitted, start temp Vite")
    ap.add_argument("--chrome", default=find_chrome())
    args = ap.parse_args()

    vite = None
    chrome = None
    tmpdir = tempfile.mkdtemp(prefix="pet11-chrome-")
    base = args.base
    try:
        if not base:
            vite_port = free_port()
            vite_cmd = [str(FRONTEND / "node_modules" / ".bin" / "vite"), "--host", "127.0.0.1", "--port", str(vite_port), "--strictPort"]
            vite = subprocess.Popen(vite_cmd, cwd=str(FRONTEND), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            base = f"http://127.0.0.1:{vite_port}"
        wait_http(base + "/")
        if vite is not None:
            # 触发 Vite 依赖预构建并等待稳定，避免首次页面加载时依赖优化重载导致动态 import 暂态失败
            try:
                urllib.request.urlopen(base + "/src/main.ts", timeout=10).read()
            except Exception:  # noqa: BLE001
                pass
            time.sleep(2.5)
        cdp_port = free_port()
        chrome_cmd = [
            args.chrome, "--headless=new", "--disable-gpu", "--no-sandbox", "--disable-dev-shm-usage",
            f"--remote-debugging-port={cdp_port}", f"--user-data-dir={tmpdir}", "--window-size=1280,900", "about:blank",
        ]
        chrome = subprocess.Popen(chrome_cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        wait_http(f"http://127.0.0.1:{cdp_port}/json")
        return asyncio.run(run(base, cdp_port))
    finally:
        for proc in (chrome, vite):
            if proc is not None:
                try:
                    proc.terminate()
                    proc.wait(timeout=5)
                except Exception:  # noqa: BLE001
                    try:
                        proc.kill()
                    except Exception:  # noqa: BLE001
                        pass
        shutil.rmtree(tmpdir, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
