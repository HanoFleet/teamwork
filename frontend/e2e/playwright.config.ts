import { defineConfig } from "@playwright/test";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));

try {
  const env = readFileSync(resolve(__dirname, "../../.env"), "utf8");
  for (const line of env.split("\n")) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith("#") || !trimmed.includes("=")) continue;
    const [key, ...rest] = trimmed.split("=");
    if (!process.env[key]) process.env[key] = rest.join("=");
  }
} catch {
  // CI injects E2E_BASE_URL / E2E_STUDENT_PASSWORD explicitly.
}

export default defineConfig({
  outputDir: process.env.PHASE23_E2E_OUTPUT || "test-results",
  testDir: ".",
  testMatch: "*.spec.ts",
  // 登录会删除同一账号的其它会话，真实后端用例共用 student_a1，并行会互相踢下线。
  workers: 1,
  // PR 事件下默认会 git fetch --depth=1 拉取基线提交，把完整克隆变成浅克隆，后续历史密钥扫描会拒绝。
  captureGitInfo: { commit: false, diff: false },
  timeout: 90_000,
  expect: { timeout: 15_000 },
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://127.0.0.1:8080",
    channel: process.env.PLAYWRIGHT_CHANNEL || undefined,
    trace: process.env.PHASE23_MANUAL_TRACE === "1" ? "off" : "retain-on-failure",
  },
});
