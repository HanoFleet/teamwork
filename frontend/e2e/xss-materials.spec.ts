import { expect, test } from "@playwright/test";
import { mkdirSync, writeFileSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import { createServer } from "node:http";

// R010/R012/R028: complete approved input, actual upload and rendered page.
const title = JSON.parse(readFileSync(new URL("../../apitest/cases/api/materials/POST/case.json",import.meta.url),"utf8")).payload as string;
test("完整标题真实上传、HTML和DOM安全处理", async ({ page, context }) => {
  expect(title).toBe("<script>alert(1)</script>");
  const password = process.env.E2E_TEACHER_PASSWORD ?? process.env.SEED_TEACHER_PASSWORD;
  const output = process.env.PHASE23_REPORT_DIR;
  const trace = process.env.PHASE23_TRACE_TEMP;
  if (!password || !output || !trace) throw new Error("isolated browser configuration required");
  mkdirSync(output, { recursive: true });
  let dialogs = 0;
  page.on("dialog", async (dialog) => { dialogs++; await dialog.dismiss(); });
  await page.addInitScript(() => {
    (window as any).__phase23Executed = 0;
    window.alert = () => { (window as any).__phase23Executed++; };
  });
  const login = await page.request.post("/api/login", { data: { username: "teacher_a", password } });
  expect(login.status()).toBe(200);
  const session = await login.json();
  const uploaded = await page.request.post("/api/materials", {
    headers: { "X-CSRF-Token": String(session.csrf_token) },
    multipart: { title, file: { name: "lesson.md", mimeType: "text/markdown", buffer: Buffer.from("# phase23 safe lesson\n") } },
  });
  expect(uploaded.status()).toBe(201);
  const material = await uploaded.json();
  const detail = await page.request.get(`/api/materials/${material.id}`);
  expect(detail.status()).toBe(200);
  expect((await detail.json()).title).toBe(title);
  const navigation = await page.goto("/materials");
  expect(navigation?.status()).toBe(200);
  const node = page.getByText(title, { exact: true }).first();
  await expect(node).toBeVisible();
  await page.waitForLoadState("networkidle");
  await context.tracing.start({ screenshots: true, snapshots: true, sources: false });
  const html = await page.content();
  const text = await node.textContent();
  const scripts = await node.locator("script").count();
  const executions = await page.evaluate(() => (window as any).__phase23Executed);
  expect(text).toBe(title);
  expect(html).toContain("&lt;script&gt;alert(1)&lt;/script&gt;");
  expect(html).not.toContain(title);
  expect(scripts).toBe(0);
  expect(executions).toBe(0);
  expect(dialogs).toBe(0);
  writeFileSync(resolve(output, "rendered.html"), html);
  writeFileSync(resolve(output, "initial-page.html"), await navigation!.text());
  writeFileSync(resolve(output, "dom.json"), JSON.stringify({ title, text, scripts, executions, dialogs, material_id: material.id, upload_status: uploaded.status(), passed: true }, null, 2));
  await page.screenshot({ path: resolve(output, "page.png"), fullPage: true });
  await context.tracing.stop({ path: trace });
});

test("真实跨站表单拒绝与Cookie策略", async ({ page, context }) => {
  const password = process.env.E2E_TEACHER_PASSWORD ?? process.env.SEED_TEACHER_PASSWORD;
  const output = process.env.PHASE23_REPORT_DIR;
  const base = process.env.E2E_BASE_URL;
  if (!password || !output || !base) throw new Error("isolated browser configuration required");
  const login = await page.request.post("/api/login", { data: { username: "teacher_a", password } });
  expect(login.status()).toBe(200);
  const cookieFlags = login.headers()["set-cookie"] || "";
  expect(cookieFlags).toContain("HttpOnly");
  expect(cookieFlags).toContain("SameSite=Lax");
  const before = await (await page.request.get("/api/skills")).json();
  const target = `${base}/api/skills/grade`;
  const server = createServer((_req, res) => {
    res.setHeader("Content-Type", "text/html");
    res.end(`<form method="POST" action="${target}"><input name="description" value="forged"><button>submit</button></form>`);
  });
  await new Promise<void>((done) => server.listen(0, done));
  const addr = server.address();
  if (!addr || typeof addr === "string") throw new Error("attacker server unavailable");
  const requests: Array<{method: string, status?: number}> = [];
  const cdp = await context.newCDPSession(page);
  await cdp.send("Network.enable");
  const ids = new Map<string,string>();
  cdp.on("Network.requestWillBeSent", (event) => { if (event.request.url === target) { ids.set(event.requestId,event.request.method); requests.push({method:event.request.method}); } });
  cdp.on("Network.responseReceived", (event) => { const method=ids.get(event.requestId); if (method) requests.push({method,status:event.response.status}); });
  try {
    await page.goto(`http://localhost:${addr.port}`);
    const sent = page.waitForRequest((r) => r.url() === target && r.method() === "POST");
    const response = page.waitForResponse((r) => r.url() === target && r.request().method() === "POST");
    await page.getByRole("button", {name:"submit"}).click();
    const posted = await sent;
    const result = await response;
    const cookieSent = Boolean((await posted.allHeaders())["cookie"]);
    expect(result.status()).toBe(405);
    expect(cookieSent).toBe(false);
    await page.goto(`http://127.0.0.1:${addr.port}`);
    const failure = await page.evaluate(async (url) => {
      try { await fetch(url, {method:"PATCH",credentials:"include",headers:{"Content-Type":"application/json"},body:JSON.stringify({description:"forged-fetch"})}); return "unexpected-success"; }
      catch (e) { return (e as Error).name; }
    },target);
    expect(failure).toBe("TypeError");
    // CDP may report a logical PATCH before preflight. It is not proof of
    // an HTTP request on the wire; server access logs are checked separately.
    expect(requests.filter((r) => r.method === "PATCH" && r.status !== undefined)).toHaveLength(0);
    const after = await (await page.request.get("/api/skills")).json();
    expect(after).toEqual(before);
    writeFileSync(resolve(output,"csrf-browser.json"),JSON.stringify({post_status:result.status(),cookie_sent:cookieSent,http_only:true,same_site:"Lax",fetch_error:failure,network:requests,patch_response_received:false,patch_wire_status:"verify server access logs",config_before:before,config_after:after,passed:true},null,2));
  } finally { await cdp.detach(); await new Promise<void>((done) => server.close(() => done())); }
});
