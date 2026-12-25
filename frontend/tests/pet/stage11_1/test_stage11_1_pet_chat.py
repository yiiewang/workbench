#!/usr/bin/env python3
"""Stage 11.1 桌宠主动聊天验证（真实 Vite + 无头 Chrome CDP，mock 仅替代 AI HTTP 接口）。

覆盖：右键菜单“聊聊天”触发靠近+气泡内对话+reply 发送/会话标记；打开 AI 面板触发靠近聊天；
业务界面信号不再产生 look 建议（业务信号 look 已删除）。不验证真实上游 AI 响应质量。
"""

from __future__ import annotations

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

MOCK = r"""
(() => {
  try {
    localStorage.setItem('workbench_auth_token','test-token');
    localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    localStorage.setItem('workbench-current-org','1');
    localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:false, muted:false, character:'guga', aiEnabled:false, visualPlayfulnessIntensity:'low'}));
    localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false,businessEvents:false,behaviorPolicy:false,businessReminders:false,uiWorldGeometry:false,uiWorldMove:false,visualPlayfulness:false}}));
    localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:120, y:160}));
  } catch (e) {}
  window.__petChatProbe = { requests: [], sessions: [], appends: [] };
  window.__unhandled = [];
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.message)); });
  const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
  const of = window.fetch.bind(window);
  window.fetch = async (input, init) => {
    const url = typeof input === 'string' ? input : (input && input.url) || '';
    const method = (init && init.method) || 'GET';
    if (url.startsWith('/api/userinfo')) return json({ user: { userId: 1, userName: 'tester', nickname: 'Tester', mobile: '', email: 'tester@example.com', isPlatformAdmin: true }, orgs: [{ orgId: 1, orgName: 'Test Org', role: 'owner', status: 'active', features: ['file','share','todo','admin'] }], currentOrgId: 1, role: 'admin', features: ['file','share','todo','admin'] });
    if (url.startsWith('/api/tree')) return json({ path: '', dirs: [], files: [] });
    if (url.startsWith('/api/tasks')) return json({});
    if (url.startsWith('/api/ai/status')) return json({ enabled: true, model: 'mock-model', default: 'mock', gateways: [{ id: 'mock', name: 'Mock', model: 'mock-model' }] });
    if (url.startsWith('/api/ai/chat') && method === 'POST') {
      const body = JSON.parse((init && init.body) || '{}');
      const idx = window.__petChatProbe.requests.length;
      window.__petChatProbe.requests.push(body);
      const reply = idx === 0
        ? '今天先完成最重要的一件事吧，有什么想聊的吗？'
        : '好的，我陪你一起梳理：先把三件待办列出来，再挑一件开始。';
      const frames = [
        'event: run_id\ndata: ' + JSON.stringify({ id: 'run-' + idx }) + '\n\n',
        'data: ' + JSON.stringify({ choices: [{ delta: { content: reply } }] }) + '\n\n',
        'data: [DONE]\n\n',
      ].join('');
      return new Response(frames, { status: 200, headers: { 'Content-Type': 'text/event-stream' } });
    }
    if (url.startsWith('/api/ai/sessions') && method === 'GET') return json({ sessions: [] });
    if (url.startsWith('/api/ai/sessions') && method === 'POST') {
      const body = JSON.parse((init && init.body) || '{}');
      window.__petChatProbe.sessions.push(body);
      return json({ id: 901 });
    }
    if (url.match(/^\/api\/ai\/sessions\/\d+\/messages/) && method === 'PUT') {
      const body = JSON.parse((init && init.body) || '{}');
      window.__petChatProbe.appends.push(body);
      return json({});
    }
    if (url.startsWith('/api/')) return json({});
    return of(input, init);
  };
})();
"""


def free_port() -> int:
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    p = s.getsockname()[1]
    s.close()
    return p


def wait_http(url: str, timeout: float = 30.0) -> None:
    end = time.time() + timeout
    while time.time() < end:
        try:
            with urllib.request.urlopen(url, timeout=1) as r:
                if r.status < 500:
                    return
        except Exception:  # noqa: BLE001
            pass
        time.sleep(0.2)
    raise RuntimeError("wait_http failed: " + url)


async def run(base: str, cdp_port: int) -> int:
    checks = []

    def check(name, ok, detail=None):
        checks.append({"name": name, "ok": bool(ok), "detail": detail if detail is not None else {}})
        print(("PASS " if ok else "FAIL ") + name + ("" if ok else " :: " + json.dumps(detail, ensure_ascii=False)[:1200]))

    errors, exceptions = [], []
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
                    exceptions.append(str(msg["params"]["exceptionDetails"])[:300])
                if msg.get("method") == "Runtime.consoleAPICalled" and msg["params"].get("type") == "error":
                    vals = [a.get("value") or a.get("description", "") for a in msg["params"].get("args", [])]
                    errors.append(" ".join(map(str, vals))[:300])
                if msg.get("id") == mid:
                    return msg.get("result", {})

        async def ev(expr):
            r = await cmd("Runtime.evaluate", {"expression": expr, "returnByValue": True, "awaitPromise": True})
            if "exceptionDetails" in r:
                return {"__exception__": str(r["exceptionDetails"])[:600]}
            return r.get("result", {}).get("value")

        async def wait_expr(expr, timeout=15.0, interval=0.1):
            end = asyncio.get_event_loop().time() + timeout
            last = None
            while asyncio.get_event_loop().time() < end:
                last = await ev(expr)
                if last:
                    return last
                await asyncio.sleep(interval)
            return last

        async def reload():
            await cmd("Page.navigate", {"url": base + "/"})
            await asyncio.sleep(0.15)
            ok = await wait_expr("(()=>{const p=document.querySelector('.pet');return !!(p&&p.getAttribute('data-ready')==='true')})()", timeout=15)
            await asyncio.sleep(0.2)
            return bool(ok)

        await cmd("Runtime.enable")
        await cmd("Page.enable")
        await cmd("Page.addScriptToEvaluateOnNewDocument", {"source": MOCK})
        await cmd("Emulation.setDeviceMetricsOverride", {"width": 1280, "height": 900, "deviceScaleFactor": 1, "mobile": False})

        # ---- 1) business-signal look removed ----
        ready = await reload()
        policy = await ev("""(async()=>{const m=await import('/src/living-pet/behavior/PetBehaviorPolicy.ts');const now=Date.now();return {ui:m.deriveBehaviorCandidate({kind:'ui-signal',signalKey:'ai-panel-opened',timestamp:now}),job:m.deriveBehaviorCandidate({kind:'action-succeeded',actionKey:'job.run',status:200,timestamp:now}),ret:m.deriveBehaviorCandidate({kind:'user-returned',timestamp:now})};})()""")
        check("business signals no longer produce look candidate; user-returned still does", ready and policy.get("ui") is None and policy.get("job") is None and isinstance(policy.get("ret"), dict) and policy["ret"].get("action") == "look", policy)

        # ---- 2) manual menu chat: approach + inline bubble + reply + persistence ----
        before = await ev("""(()=>{const r=document.querySelector('.pet').getBoundingClientRect();return {left:r.left,top:r.top};})()""")
        await ev("window.dispatchEvent(new PointerEvent('pointermove',{bubbles:true,clientX:500,clientY:400,pointerId:9,pointerType:'mouse'}));true")
        triggered = await ev("""(async()=>{const pet=document.querySelector('.pet');const r=pet.getBoundingClientRect();pet.dispatchEvent(new MouseEvent('contextmenu',{bubbles:true,cancelable:true,clientX:r.x+30,clientY:r.y+30}));await new Promise(res=>setTimeout(res,40));const btn=Array.from(document.querySelectorAll('.pet-menu button')).find(b=>(b.textContent||'').trim()==='聊聊天');if(!btn)return {err:'no-chat-menu'};btn.click();return {ok:true};})()""")
        chat_open = await wait_expr("(()=>!!document.querySelector('.pet-speech.is-chat'))()", timeout=8)
        after = await ev("""(()=>{const r=document.querySelector('.pet').getBoundingClientRect();const s=document.querySelector('.pet-speech.is-chat');const line=document.querySelector('.pet-chat-line.is-pet .pet-chat-text');const input=document.querySelector('.pet-chat-input');return {left:r.left,top:r.top,hasInput:!!input,title:document.querySelector('.pet-chat-title')?.textContent,line:line?line.textContent:null,moved:Math.hypot(r.left-""" + str(before["left"]) + """,r.top-""" + str(before["top"]) + """),bubble: s?s.getBoundingClientRect():null,innerWidth:window.innerWidth,innerHeight:window.innerHeight};})()""")
        check("manual '聊聊天' approaches user, opens pet-initiated chat bubble with input", triggered.get("ok") and bool(chat_open) and after.get("hasInput") is True and after.get("title") == "AI 桌宠发起" and after.get("moved", 0) > 40 and after.get("line") and "最重要" in after.get("line"), {"triggered": triggered, "before": before, "after": after})
        await asyncio.sleep(0.25)
        first_req = await ev("(()=>window.__petChatProbe.requests[0]||null)()")
        sys_text = next((m.get("content", "") for m in (first_req or {}).get("messages", []) if m.get("role") == "system"), "")
        check("initial chat request uses AI chat protocol with pet-initiated system prompt", bool(first_req) and "桌面宠物" in sys_text and any(m.get("role") == "user" and ("聊聊天" in m.get("content", "") or "AI 助手面板" in m.get("content", "")) for m in first_req.get("messages", [])), {"request": first_req})

        reply = await ev("""(async()=>{const input=document.querySelector('.pet-chat-input');const setter=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;setter.call(input,'帮我安排一下今天的工作');input.dispatchEvent(new Event('input',{bubbles:true}));await new Promise(r=>setTimeout(r,30));document.querySelector('.pet-chat-form').dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));return true;})()""")
        reply_ok = await wait_expr("(()=>{const lines=Array.from(document.querySelectorAll('.pet-chat-line'));return lines.length>=2 && lines.some(l=>l.classList.contains('is-pet') && (l.textContent||'').includes('好的，我陪你')) ;})()", timeout=5)
        await asyncio.sleep(0.3)
        probe = await ev("(()=>window.__petChatProbe)()")
        reqs = probe.get("requests", [])
        second = reqs[1] if len(reqs) > 1 else {}
        second_roles = [m.get("role") for m in second.get("messages", [])]
        second_content = " ".join(m.get("content", "") for m in second.get("messages", []))
        check("reply sends user message + prior assistant history through existing AI chat stream", bool(reply) and bool(reply_ok) and len(reqs) >= 2 and "user" in second_roles and "帮我安排一下今天的工作" in second_content and "今天先完成最重要的一件事" in second_content, {"reply": reply, "replyOk": bool(reply_ok), "second": second})
        sessions = probe.get("sessions", [])
        check("pet-initiated conversation persisted with 桌宠发起 title via existing session API", len(sessions) >= 1 and str(sessions[0].get("title", "")).startswith("桌宠发起 ·") and any(m.get("role") == "assistant" for m in sessions[0].get("messages", [])), {"sessions": sessions})
        closed = await ev("""(async()=>{document.querySelector('.pet-chat-close').click();await new Promise(r=>setTimeout(r,50));return !document.querySelector('.pet-speech.is-chat');})()""")
        check("close button dismisses pet chat bubble", closed is True, {"closed": closed})

        # ---- 3) AI panel opened triggers approach + chat ----
        ready = await reload()
        await ev("window.dispatchEvent(new PointerEvent('pointermove',{bubbles:true,clientX:400,clientY:350,pointerId:10,pointerType:'mouse'}));true")
        await wait_expr("(()=>!!document.querySelector('.ai-fab'))()", timeout=8)
        before2 = await ev("(()=>{const r=document.querySelector('.pet').getBoundingClientRect();return {left:r.left,top:r.top};})()")
        opened = await ev("""(async()=>{const fab=document.querySelector('.ai-fab');if(!fab)return {err:'no-ai-fab'};fab.click();return {ok:true};})()""")
        panel_ok = await wait_expr("(()=>!!document.querySelector('.ai-panel'))()", timeout=5)
        chat2 = await wait_expr("(()=>!!document.querySelector('.pet-speech.is-chat'))()", timeout=8)
        after2 = await ev("""(()=>{const r=document.querySelector('.pet').getBoundingClientRect();return {left:r.left,top:r.top,title:document.querySelector('.pet-chat-title')?.textContent,line:document.querySelector('.pet-chat-line.is-pet .pet-chat-text')?.textContent||null,requests:window.__petChatProbe.requests.length};})()""")
        moved2 = ((after2.get("left", 0) - before2.get("left", 0)) ** 2 + (after2.get("top", 0) - before2.get("top", 0)) ** 2) ** 0.5
        check("opening AI panel triggers pet approach and proactive chat", opened.get("ok") and bool(panel_ok) and bool(chat2) and after2.get("title") == "AI 桌宠发起" and after2.get("line") and moved2 > 30 and after2.get("requests", 0) >= 1, {"opened": opened, "panel": bool(panel_ok), "chat": bool(chat2), "before": before2, "after": after2, "moved": moved2})

        unhandled = await ev("(()=>window.__unhandled||[])()")
        check("no console errors / runtime exceptions / unhandled rejections", not errors and not exceptions and not unhandled, {"errors": errors[:5], "exceptions": exceptions[:5], "unhandled": unhandled[:5]})

    passed = all(c["ok"] for c in checks) and len(checks) > 0
    print("RESULT", "PASS" if passed else "FAIL", f"total={len(checks)} failed={sum(1 for c in checks if not c['ok'])}")
    return 0 if passed else 1


def main() -> int:
    vite = None
    chrome = None
    tmpdir = tempfile.mkdtemp(prefix="petchat-chrome-")
    try:
        vp = free_port()
        vite = subprocess.Popen([str(FRONTEND / "node_modules" / ".bin" / "vite"), "--host", "127.0.0.1", "--port", str(vp), "--strictPort"], cwd=str(FRONTEND), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        base = f"http://127.0.0.1:{vp}"
        wait_http(base + "/")
        try:
            urllib.request.urlopen(base + "/src/main.ts", timeout=10).read()
        except Exception:  # noqa: BLE001
            pass
        time.sleep(2.5)
        cdp_port = free_port()
        chrome_path = shutil.which("google-chrome") or "/usr/bin/google-chrome"
        chrome = subprocess.Popen([chrome_path, "--headless=new", "--disable-gpu", "--no-sandbox", "--disable-dev-shm-usage", f"--remote-debugging-port={cdp_port}", f"--user-data-dir={tmpdir}", "--window-size=1280,900", "about:blank"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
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
