import { Picker } from "./directory-picker";
import { useState } from "react";
import {
  History as HistoryIcon,
  LoaderCircle,
  Pencil,
  Play,
  Plus,
  Trash2,
} from "lucide-react";
import {
  api,
  active,
  root,
  destinationLabel,
  writeIssue,
  refresh,
  type Task,
  type Place,
  type Source,
  type Job,
  type Workspace,
} from "./data";
import { Action, State, askMessage } from "./controls";

import { status, StatusIcon, time } from "./history";
type Notify = { notify: (msg: string, action?: "activity") => void };
function Editor({
  sources,
  task,
  close,
  notify,
}: {
  sources: Source[];
  task?: Task;
  close: () => void;
} & Notify) {
  const roots = sources.filter((s) => s.path),
    clouds = sources.filter((s) => !s.path);
  const initial = !task || roots.some((s) => s.id === task.source.sourceId);
  const [upload, set] = useState(initial);
  const [nas, left] = useState(
    (initial ? task?.source : task?.target) ?? root(roots[0].id),
  );
  const [cloud, right] = useState(
    (initial ? task?.target : task?.source) ?? root(clouds[0].id),
  );
  const [expanded, expand] = useState<boolean>();
  const issue = writeIssue(
    sources.find((s) => s.id === (upload ? cloud : nas).sourceId),
  );
  return (
    <div className="panel-subview">
      <button type="button" className="link" onClick={close}>
        ‹ 返回同步任务
      </button>
      <Action
        text={task ? "保存任务" : "创建任务"}
        disabled={!!issue}
        submit={async (form) => {
          await api("saveTask", {
            id: task?.id,
            name: String(form.get("name")),
            source: upload ? nas : cloud,
            target: upload ? cloud : nas,
          });
          await refresh("workspace");
          notify(task ? "已保存同步任务" : "已创建同步任务");
          close();
        }}
      >
        <label>
          任务名称
          <input
            name="name"
            required
            defaultValue={task?.name}
            placeholder="例如，照片备份"
          />
        </label>
        <div className="tabs">
          <button
            type="button"
            aria-pressed={!upload}
            onClick={() => set(false)}
          >
            云盘 → NAS
          </button>
          <button type="button" aria-pressed={upload} onClick={() => set(true)}>
            NAS → 云盘
          </button>
        </div>
        {[upload, !upload].map((local, i) => {
          const loc = local ? nas : cloud;
          return (
            <div key={String(local)} className="endpoint">
              <button
                type="button"
                aria-expanded={expanded === local}
                onClick={() => expand(expanded === local ? undefined : local)}
              >
                <span>
                  <small>
                    {i ? "目标" : "来源"} · {local ? "NAS" : "云盘"}
                  </small>
                  {destinationLabel(loc, sources)}
                </span>
                <Pencil />
              </button>
              {expanded === local && (
                <Picker
                  loc={loc}
                  change={local ? left : right}
                  options={local ? roots : clouds}
                />
              )}
            </div>
          );
        })}
        {issue && <small role="alert">{issue}，请选择可写目标</small>}
        <small>
          仅复制新增文件，保留目标内容。内容相同则跳过，同名但内容不同则报告冲突。
        </small>
      </Action>
    </div>
  );
}

export function Tasks({
  data,
  jobs,
  notify,
  createOpen = false,
  onCloseCreate,
  onViewHistory,
}: {
  data: Workspace;
  jobs: Job[];
  createOpen?: boolean;
  onCloseCreate?: () => void;
  onViewHistory: (taskId: string, taskName: string) => void;
} & Notify) {
  const [editor, edit] = useState<Task | "new">(),
    [remove, setRemove] = useState<Task>(),
    [pending, set] = useState("");
  const activeEditor = editor || (createOpen ? "new" : undefined);
  const closeEditor = () => {
    edit(undefined);
    onCloseCreate?.();
  };
  if (remove) {
    return (
      <Action
        text="确认删除"
        danger
        submit={async () => {
          await api("deleteTask", { id: remove.id });
          await refresh("workspace");
          notify("已删除同步任务");
          setRemove(undefined);
        }}
      >
        <p>删除「{remove.name}」？两端文件都将保留。</p>
        <button
          type="button"
          className="outline"
          onClick={() => setRemove(undefined)}
        >
          取消
        </button>
      </Action>
    );
  }
  if (activeEditor) {
    return (
      <Editor
        sources={data.sources}
        task={activeEditor === "new" ? undefined : activeEditor}
        close={closeEditor}
        notify={notify}
      />
    );
  }
  if (!data.tasks.length) {
    return <State text="暂无同步任务。点击右上角「新建任务」开始配置。" />;
  }
  return (
    <div>
      {data.tasks.map((t) => {
        const runs = jobs
            .filter((j) => j.taskId === t.id)
            .sort((a, b) => Number(b.updated) - Number(a.updated)),
          last = runs[0],
          busy = runs.some(active) || pending === t.id;
        const fullRoute =
          destinationLabel(t.source, data.sources) +
          " → " +
          destinationLabel(t.target, data.sources);
        return (
          <article className="panel-item history-item" key={t.id}>
            <div className="history-top">
              <strong className="truncate task-name" title={t.name}>
                {t.name}
              </strong>
              <span className={"status-badge " + (last?.status || "")}>
                {last && <StatusIcon status={last.status} />}
                {last ? status[last.status] : "未运行"}
              </span>
              <span className="task-actions">
                <button
                  title={busy ? "同步中" : "立即同步"}
                  aria-label={busy ? "同步中" : "立即同步 " + t.name}
                  disabled={busy}
                  onClick={async () => {
                    set(t.id);
                    try {
                      await api("runTask", { id: t.id });
                      await refresh("jobs");
                      notify("同步已加入传输", "activity");
                    } catch (e) {
                      notify(askMessage(e));
                    } finally {
                      set("");
                    }
                  }}
                >
                  {busy ? <LoaderCircle className="spin" /> : <Play />}
                </button>
                <span className="row-actions">
                  <button
                    title="查看运行记录"
                    aria-label={"查看 " + t.name + " 运行记录"}
                    onClick={() => onViewHistory(t.id, t.name)}
                  >
                    <HistoryIcon />
                  </button>
                  <button
                    title="编辑任务"
                    disabled={busy}
                    onClick={() => edit(t)}
                  >
                    <Pencil />
                  </button>
                  <button
                    disabled={busy}
                    title="删除任务"
                    onClick={() => setRemove(t)}
                  >
                    <Trash2 />
                  </button>
                </span>
              </span>
            </div>
            <div className="truncate history-route" title={fullRoute}>
              {fullRoute}
            </div>
            {last && (
              <small className="task-time">最近运行 {time(last)}</small>
            )}
          </article>
        );
      })}
    </div>
  );
}
