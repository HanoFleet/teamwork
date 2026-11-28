import { useEffect, useState, type FormEvent } from "react";
import { Navigate, useNavigate } from "react-router-dom";
import { api, ApiError, getMe, type Me } from "../api";

type AuditEntry = {
  id: number;
  occurred_at: string;
  operator_username: string;
  operator_role: string;
  operator_id?: number;
  operation: string;
  object_type: string;
  object_id: string;
  result_status: string;
  skill_key?: string;
  duration_ms?: number;
};

type Task = {
  task_id: string;
  type: string;
  status: string;
  attempts: number;
  created_at: string;
  started_at?: string;
  finished_at?: string;
  error?: string;
  result?: { score: number; feedback: string };
};

type Read<T> = { data: T } | { error: string };

const eventLabel: Record<string, string> = {
  "grade.enqueue": "批改入队",
  "skill.terminal": "技能执行终态",
};
const taskStatus: Record<string, string> = {
  pending: "等待批改",
  running: "正在批改",
  succeeded: "批改完成",
  failed: "批改失败",
  dead: "已停止处理",
};

function time(value?: string) {
  return value ? new Date(value).toLocaleString() : "—";
}

function message(error: unknown) {
  if (error instanceof ApiError) {
    if (error.status === 403) return "当前账号没有查看权限。";
    if (error.status === 404) return "找不到任务或当前账号无法查看。";
    if (error.status === 400) return "筛选条件无效，请修改后重试。";
  }
  return "暂时无法加载，请稍后重试。";
}

export function TaskAuditGate() {
  const [session, setSession] = useState<Read<Me | null>>();
  const [retry, setRetry] = useState(0);
  useEffect(() => {
    let current = true;
    getMe().then(
      me => { if (current) setSession({ data: me }); },
      error => {
        if (!current) return;
        setSession(error instanceof ApiError && error.status === 401
          ? { data: null }
          : { error: message(error) });
      },
    );
    return () => { current = false; };
  }, [retry]);
  if (!session) return <p className="boot" role="status">正在确认会话…</p>;
  if ("error" in session) return <div className="boot" role="alert">{session.error}{" "}
    <button onClick={() => { setSession(undefined); setRetry(retry + 1); }}>重试</button>
  </div>;
  if (!session.data) return <Navigate to="/login" replace />;
  if (session.data.role !== "teacher") return <Navigate to="/materials" replace />;
  return <TaskAudit me={session.data} />;
}

function TaskAudit({ me }: { me: Me }) {
  const navigate = useNavigate();
  const [query, setQuery] = useState("limit=100");
  const [queryError, setQueryError] = useState("");
  const [list, setList] = useState<Read<AuditEntry[]>>();
  const [taskId, setTaskId] = useState("");
  const [task, setTask] = useState<Read<Task>>();
  const [listAttempt, setListAttempt] = useState(0);
  const [taskAttempt, setTaskAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    api<{ logs: AuditEntry[] }>(`/api/audit-logs?${query}`, { signal: controller.signal }).then(
      ({ logs }) => { if (!controller.signal.aborted) setList({ data: logs }); },
      error => {
        if (controller.signal.aborted) return;
        if (error instanceof ApiError && error.status === 401) navigate("/login", { replace: true });
        else setList({ error: message(error) });
      },
    );
    return () => controller.abort();
  }, [navigate, query, listAttempt]);

  useEffect(() => {
    if (!taskId) return;
    const controller = new AbortController();
    api<Task>(`/api/tasks/${encodeURIComponent(taskId)}`, { signal: controller.signal }).then(
      data => { if (!controller.signal.aborted) setTask({ data }); },
      error => {
        if (controller.signal.aborted) return;
        if (error instanceof ApiError && error.status === 401) navigate("/login", { replace: true });
        else setTask({ error: message(error) });
      },
    );
    return () => controller.abort();
  }, [navigate, taskId, taskAttempt]);

  function applyFilters(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const params = new URLSearchParams({ limit: "100" });
    const skill = String(form.get("skill_key")).trim();
    const operator = String(form.get("operator_id")).trim();
    const from = String(form.get("from"));
    const to = String(form.get("to"));
    if (from && to && new Date(from) > new Date(to)) {
      setQueryError("开始时间应早于或等于结束时间。");
      return;
    }
    setQueryError("");
    if (skill) params.set("skill_key", skill);
    if (operator) params.set("operator_id", operator);
    if (from) params.set("from", new Date(from).toISOString());
    if (to) params.set("to", new Date(to).toISOString());
    setList(undefined);
    setTaskId("");
    setTask(undefined);
    setQuery(params.toString());
    setListAttempt(value => value + 1);
  }

  return (
    <div className="app-shell task-audit">
      <header className="top">
        <div className="who"><strong>任务审计</strong><span>{me.username} · {me.class_name} 班</span></div>
        <div className="top-actions"><button type="button" onClick={() => navigate("/materials")}>材料</button></div>
      </header>
      <main className="audit-layout">
        <section className="card audit-list" aria-label="审计记录">
          <h1>审计记录</h1>
          <form className="audit-filters" onSubmit={applyFilters}>
            <label>技能<input name="skill_key" maxLength={64} placeholder="例如 grade" /></label>
            <label>操作者 ID<input name="operator_id" inputMode="numeric" pattern="[1-9][0-9]*" /></label>
            <label>开始时间<input name="from" type="datetime-local" /></label>
            <label>结束时间<input name="to" type="datetime-local" /></label>
            <button type="submit" className="primary" disabled={!list}>筛选</button>
          </form>
          {queryError && <p className="form-error" role="alert">{queryError}</p>}
          {!list ? <p className="audit-loading" role="status">正在读取审计记录…</p>
            : "error" in list ? <p role="alert">{list.error}{" "}
              <button onClick={() => { setList(undefined); setListAttempt(value => value + 1); }}>重试</button></p>
            : list.data.length === 0 ? <p className="empty">没有匹配的审计记录，请调整筛选条件。</p>
            : <ul className="audit-events">
              {list.data.map(entry => (
                <li key={entry.id} className="card">
                  <dl className="audit-fields">
                    <div><dt>时间</dt><dd>{time(entry.occurred_at)}</dd></div>
                    <div><dt>操作者</dt><dd>{entry.operator_username} · {entry.operator_role}{entry.operator_id ? ` · ID ${entry.operator_id}` : ""}</dd></div>
                    <div><dt>操作类型</dt><dd>{eventLabel[entry.operation] && `${eventLabel[entry.operation]} · `}{entry.operation}</dd></div>
                    <div><dt>对象类型</dt><dd>{entry.object_type}</dd></div>
                    <div><dt>对象 ID</dt><dd>{entry.object_id}</dd></div>
                    <div><dt>事件结果</dt><dd>{entry.result_status}</dd></div>
                    <div><dt>技能</dt><dd>{entry.skill_key || "—"}</dd></div>
                    {entry.duration_ms !== undefined && <div><dt>耗时</dt><dd>{entry.duration_ms} ms</dd></div>}
                  </dl>
                  {entry.object_type === "task" && (
                    <button type="button" className="primary" aria-controls="audit-task"
                      aria-expanded={taskId === entry.object_id}
                      onClick={() => {
                        setTask(undefined);
                        setTaskId(entry.object_id);
                        setTaskAttempt(value => value + 1);
                        document.getElementById("audit-task")?.focus();
                      }}>查看任务详情</button>
                  )}
                </li>
              ))}
            </ul>}
        </section>
        <section className="card audit-task" id="audit-task" tabIndex={-1} aria-labelledby="audit-task-title">
          <h2 id="audit-task-title">任务详情</h2>
          {taskId && <p>{taskId}</p>}
          {!taskId ? <p>选择一条任务事件查看批改状态。</p>
            : !task ? <p className="audit-loading" role="status">正在读取任务详情…</p>
            : "error" in task ? <p role="alert">{task.error}{" "}
              <button onClick={() => { setTask(undefined); setTaskAttempt(value => value + 1); }}>重试</button></p>
            : <dl className="audit-fields">
              <div><dt>任务状态</dt><dd>{taskStatus[task.data.status] ?? task.data.status}</dd></div>
              <div><dt>任务类型</dt><dd>{task.data.type}</dd></div>
              <div><dt>尝试次数</dt><dd>{task.data.attempts}</dd></div>
              <div><dt>创建时间</dt><dd>{time(task.data.created_at)}</dd></div>
              <div><dt>开始时间</dt><dd>{time(task.data.started_at)}</dd></div>
              <div><dt>完成时间</dt><dd>{time(task.data.finished_at)}</dd></div>
              {task.data.error && <div><dt>错误信息</dt><dd>{task.data.error}</dd></div>}
              {task.data.status === "succeeded" && task.data.result && <>
                <div><dt>分数</dt><dd>{task.data.result.score}</dd></div>
                <div><dt>评语</dt><dd>{task.data.result.feedback}</dd></div>
              </>}
            </dl>}
        </section>
      </main>
    </div>
  );
}
