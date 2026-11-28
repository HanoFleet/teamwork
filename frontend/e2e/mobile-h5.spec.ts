import { expect, request, test } from "@playwright/test";

test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

test("mobile-h5 / 窄屏提交、完成和跨班隔离", async ({ page, baseURL }, testInfo) => {
  const password = process.env.E2E_STUDENT_PASSWORD ?? process.env.SEED_STUDENT_A_PASSWORD;
  const bPassword = process.env.E2E_STUDENT_B_PASSWORD ?? process.env.SEED_STUDENT_B_PASSWORD;
  test.skip(!password || !bPassword, "需要隔离环境 A1／B1 合成账号");
  const b = await request.newContext({ baseURL });
  const observed = new Set<string>();
  const reads: Promise<void>[] = [];
  page.on("response", (response) => {
    if (new URL(response.url()).pathname.startsWith("/api/tasks/") && response.ok()) {
      reads.push(response.json().then((body) => { observed.add(body.status); }));
    }
  });
  try {
    expect((await b.post("/api/login", { data: { username: "student_b1", password: bPassword } })).status()).toBe(200);
    const materials = await b.get("/api/materials");
    expect(materials.status()).toBe(200);
    const material = (await materials.json()).materials[0];
    expect(material.id).toBeGreaterThan(0);
    const detail = `/api/materials/${material.id}`;
    expect((await b.get(detail)).status()).toBe(200);

    await page.goto("/login");
    await page.getByLabel("用户名").fill("student_a1");
    await page.getByLabel("密码").fill(password!);
    const logged = page.waitForResponse((r) => new URL(r.url()).pathname === "/api/login");
    await page.getByRole("button", { name: "登录", exact: true }).click();
    expect((await logged).status()).toBe(200);
    await page.waitForURL("**/materials");
    await page.goto("/assignments");
    await page.getByLabel("已发布作业").selectOption({ index: 1 });
    await page.getByLabel("作答正文").fill(`函数单调性 实验 结论 Phase35-${Date.now()}`);
    const accepted = page.waitForResponse((r) => /\/api\/submissions\/\d+\/grade$/.test(new URL(r.url()).pathname));
    await page.getByRole("button", { name: "提交并批改" }).click();
    const response = await accepted;
    expect(response.status()).toBe(202);
    const task = await response.json();
    expect(task.status).toBe("pending");
    expect(task.task_id).toBeTruthy();
    expect(task).not.toHaveProperty("score");
    await expect(page.getByText(task.task_id, { exact: true })).toBeVisible();
    await expect(page.getByRole("status", { name: "", exact: true }).filter({ hasText: "批改完成" })).toBeVisible({ timeout: 60_000 });
    await expect(page.getByText(/分数：/)).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
    const denied = await page.request.get(detail);
    expect(denied.status()).toBe(404);
    expect(await denied.text()).not.toContain(material.title);
    await Promise.all(reads);
    expect(observed.has("succeeded")).toBeTruthy();
    await testInfo.attach("mobile-http-summary", {
      body: JSON.stringify({ viewport: [390, 844], login: 200, accepted: 202, taskId: task.task_id, initial: task.status, observed: [...observed], crossClass: denied.status() }),
      contentType: "application/json",
    });
  } finally {
    await b.dispose();
  }
});

test("mobile-h5 / 异源登录与预检不获许可", async ({ request }) => {
  const origin = "https://cross-origin.invalid";
  const preflight = await request.fetch("/api/login", {
    method: "OPTIONS",
    headers: { Origin: origin, "Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "content-type" },
  });
  expect(preflight.headers()["access-control-allow-origin"]).toBeUndefined();
  const denied = await request.post("/api/login", { headers: { Origin: origin }, data: {} });
  expect(denied.status()).toBe(403);
  expect(denied.headers()["set-cookie"]).toBeUndefined();
});
