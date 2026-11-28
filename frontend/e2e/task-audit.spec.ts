import { expect, test, type Page } from "@playwright/test";

const id = "01M8E80ZKA84BZD7K3R7JSBAJT";
const at = "2026-11-27T10:15:12Z";
const entries = [
  { id: 1, operation: "grade.enqueue", result_status: "accepted" },
  { id: 2, operation: "skill.terminal", result_status: "success", duration_ms: 4500 },
].map(e => ({ ...e, occurred_at: at, object_id: id, object_type: "task", skill_key: "grade", operator_username: "fixture", operator_role: "student", operator_id: 2 }));

async function session(page: Page, role?: "teacher" | "student") {
  await page.route("**/api/me", route => role
    ? route.fulfill({ json: { username: role, role, class_name: "A" } })
    : route.fulfill({ status: 401, json: { error: "unauthorized" } }));
  await page.route("**/api/materials**", route => route.fulfill({ json: { materials: [] } }));
}

test("teacher navigation, filters and task detail in mobile and desktop layouts", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await session(page, "teacher");
  await page.route("**/api/audit-logs?*", route => route.fulfill({ json: { logs: entries } }));
  await page.route("**/api/tasks/" + id, route => route.fulfill({ json: {
    task_id: id, type: "grade", status: "succeeded", attempts: 1, created_at: at, finished_at: at,
    result: { score: 81, feedback: "合成测试评语" },
  } }));
  const noOverflow = () => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth);
  await page.goto("/materials");
  await expect(page.getByRole("button", { name: "任务审计" })).toBeVisible();
  expect(await noOverflow()).toBe(true);
  await page.getByRole("button", { name: "任务审计" }).click();
  await expect(page).toHaveURL(/\/task-audit$/);
  const enqueue = page.getByRole("listitem").filter({ hasText: "grade.enqueue" });
  const terminal = page.getByRole("listitem").filter({ hasText: "skill.terminal" });
  await expect(enqueue).toContainText("accepted");
  await expect(terminal).toContainText("success");
  await expect(enqueue).toContainText(id);
  await expect(terminal).toContainText(id);
  await page.getByLabel("技能").fill("grade");
  await page.getByLabel("操作者 ID").fill("2");
  await page.getByLabel("开始时间").fill("2026-11-27T17:00");
  await page.getByLabel("结束时间").fill("2026-11-27T19:00");
  const [from, to] = await page.evaluate(() => ["2026-11-27T17:00", "2026-11-27T19:00"].map(t => new Date(t).toISOString()));
  const filtered = page.waitForRequest(r => r.url().includes("skill_key=grade"));
  await page.getByRole("button", { name: "筛选" }).click();
  expect(Object.fromEntries(new URL((await filtered).url()).searchParams)).toEqual({ limit: "100", skill_key: "grade", operator_id: "2", from, to });
  const task = page.waitForRequest(r => r.url().endsWith("/api/tasks/" + id));
  await enqueue.getByRole("button", { name: "查看任务详情" }).click();
  expect((await task).method()).toBe("GET");
  const detail = page.getByRole("region", { name: "任务详情" });
  await expect(detail).toContainText("批改完成");
  await expect(detail).toContainText("合成测试评语");
  expect(await noOverflow()).toBe(true);
  await page.setViewportSize({ width: 1440, height: 900 });
  expect(await noOverflow()).toBe(true);
});

for (const role of ["student", undefined] as const) {
  test("direct route requires teacher: " + (role ?? "anonymous"), async ({ page }) => {
    await session(page, role);
    let requests = 0;
    await page.route("**/api/audit-logs?*", route => {
      requests++;
      return route.fulfill({ status: 403 });
    });
    await page.goto("/task-audit");
    await expect(page).toHaveURL(role ? /\/materials$/ : /\/login$/);
    await expect(page.getByRole("button", { name: "任务审计" })).toHaveCount(0);
    expect(requests).toBe(0);
  });
}

test("audit response errors, retry, empty list and reversed dates", async ({ page }) => {
  await session(page, "teacher");
  let calls = 0;
  await page.route("**/api/audit-logs?*", route => ++calls === 1
    ? route.fulfill({ status: 503, json: { error: "unavailable" } })
    : route.fulfill({ json: { logs: [] } }));
  await page.goto("/task-audit");
  await expect(page.getByRole("alert")).toContainText("暂时无法加载");
  await page.getByRole("button", { name: "重试" }).click();
  await expect(page.getByText("没有匹配的审计记录")).toBeVisible();
  await page.getByLabel("开始时间").fill("2026-11-28T17:00");
  await page.getByLabel("结束时间").fill("2026-11-27T19:00");
  await page.getByRole("button", { name: "筛选" }).click();
  await expect(page.getByRole("alert")).toContainText("开始时间应早于或等于结束时间");
  expect(calls).toBe(2);
});

test("accepted event can link to pending task or unavailable task", async ({ page }) => {
  await session(page, "teacher");
  await page.route("**/api/audit-logs?*", route => route.fulfill({ json: { logs: [entries[0]] } }));
  let calls = 0;
  await page.route("**/api/tasks/" + id, route => ++calls === 1
    ? route.fulfill({ json: { task_id: id, type: "grade", status: "pending", attempts: 0, created_at: at } })
    : route.fulfill({ status: 404, json: { error: "not_found" } }));
  await page.goto("/task-audit");
  const open = page.getByRole("button", { name: "查看任务详情" });
  await open.click();
  await expect(page.getByRole("region", { name: "任务详情" })).toContainText("等待批改");
  await open.click();
  await expect(page.getByRole("alert")).toContainText("找不到任务或当前账号无法查看");
});
