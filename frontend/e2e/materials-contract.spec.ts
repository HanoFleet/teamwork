import { expect, test } from "@playwright/test";

const title = "合成班级材料";

test("刷新按服务端会话显示上传入口，材料请求 401 后清除页面", async ({ page }) => {
  let role: "student" | "teacher" = "student";
  let meReads = 0;
  let expired = false;
  await page.addInitScript(() => {
    localStorage.setItem("role", "teacher");
    localStorage.setItem("campusclaw-role", "teacher");
  });
  await page.route("**/api/me", route => {
    meReads++;
    return expired
      ? route.fulfill({ status: 401, json: { error: "unauthorized" } })
      : route.fulfill({ json: { username: "fixture", role, class_name: "A" } });
  });
  await page.route("**/api/materials**", route => expired
    ? route.fulfill({ status: 401, json: { error: "unauthorized" } })
    : route.fulfill({ json: { materials: [{ id: 1, title, kind: "md" }] } }));

  await page.goto("/materials");
  await expect(page.getByText(title)).toBeVisible();
  await expect(page.locator("#upload-input")).toHaveCount(0);
  const before = meReads;
  role = "teacher";
  await page.reload();
  await expect(page.locator("#upload-input")).toHaveCount(1);
  expect(meReads).toBeGreaterThan(before);
  await expect(page.getByText(title)).toBeVisible();
  expired = true;
  await page.getByRole("textbox", { name: "搜索本班材料" }).fill("触发新请求");
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByText(title)).toHaveCount(0);
});

test("材料主题、视图和命令面板保持本班范围", async ({ page }) => {
  await page.route("**/api/me", route => route.fulfill({
    json: { username: "fixture", role: "student", class_name: "A" },
  }));
  await page.route("**/api/materials**", route => route.fulfill({ json: { materials: [] } }));
  await page.goto("/materials");
  await expect(page.locator(".cards.list")).toBeVisible();
  await page.getByRole("button", { name: "网格" }).click();
  await expect(page.locator(".cards.grid")).toBeVisible();
  await page.getByRole("button", { name: "深色" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.keyboard.press("Control+k");
  const palette = page.getByRole("dialog", { name: "命令面板" });
  await expect(palette).toBeVisible();
  await expect(palette.getByRole("button").first()).toBeVisible();
  await expect(palette.getByRole("button", { name: /班级|换班|切班/ })).toHaveCount(0);
});

for (const scenario of [
  { status: 201, message: "已写入知识库" },
  { status: 400, message: "文件未被接受" },
]) {
  test(`教师上传显示进度和 ${scenario.status} 反馈`, async ({ page }) => {
    await page.addInitScript(() => {
      const send = XMLHttpRequest.prototype.send;
      XMLHttpRequest.prototype.send = function (body) {
        if (body instanceof FormData && body.has("file")) {
          this.upload.dispatchEvent(new ProgressEvent("progress", {
            lengthComputable: true, loaded: 1, total: 2,
          }));
        }
        send.call(this, body);
      };
    });
    await page.route("**/api/me", route => route.fulfill({
      json: { username: "fixture", role: "teacher", class_name: "A" },
    }));
    await page.route("**/api/materials/1", route => route.fulfill({
      json: { id: 1, title, body: "fixture", created_at: "2026-11-27T00:00:00Z" },
    }));
    let release = () => {};
    const readyToReply = new Promise<void>(resolve => { release = resolve; });
    await page.route("**/api/materials", async route => {
      if (route.request().method() !== "POST") {
        await route.fulfill({ json: { materials: [] } });
        return;
      }
      await readyToReply;
      await route.fulfill({ status: scenario.status, json: { id: 1 } });
    });
    await page.goto("/materials");
    try {
      await page.locator("#upload-input").setInputFiles({
        name: "fixture.md", mimeType: "text/markdown", buffer: Buffer.from("fixture"),
      });
      await expect(page.locator(".progress")).toHaveAttribute("aria-valuenow", /^(50|100)$/);
    } finally {
      release();
    }
    await expect(page.getByText(scenario.message, { exact: true })).toBeVisible();
    await expect(page.locator(".progress")).toHaveCount(0);
  });
}
