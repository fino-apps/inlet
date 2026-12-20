import { Picker } from "./directory-picker";
import { useState } from "react";
import { LoaderCircle, Pencil, Play, Plus, Trash2 } from "lucide-react";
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
import { Dialog, Action, State, askMessage } from "./controls";

import { History, status, StatusIcon, time } from "./history";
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
    <Dialog drawer title={task ? "编辑同步任务" : "新建同步任务"} close={close}>
      <Action
        text="保存任务"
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
          <button type="button" aria-pressed={upload} onClick={() => set(true)}>
            NAS → 云盘
          </button>
          <button
            type="button"
            aria-pressed={!upload}
            onClick={() => set(false)}
          >
            云盘 → NAS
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
    </Dialog>
  );
}

export function Tasks({
  data,
  jobs,
  notify,
}: { data: Workspace; jobs: Job[] } & Notify) {
  const [editor, edit] = useState<Task | "new">(),
    [remove, setRemove] = useState<Task>(),
    [pending, set] = useState("");
  const source = (p: Place) => data.sources.find((s) => s.id === p.sourceId);
  return (
    <main className="tasks">
      <section>
        <div className="line">
          <h1>同步任务</h1>
          <button className="primary" onClick={() => edit("new")}>
            <Plus />
            新建任务
          </button>
        </div>
        {!data.tasks.length && (
          <State text="暂无任务。新建任务后，可随时手动同步两个目录。" />
        )}
        {data.tasks.map((t) => {
          const runs = jobs
              .filter((j) => j.taskId === t.id)
              .sort((a, b) => Number(b.updated) - Number(a.updated)),
            last = runs[0],
            busy = runs.some(active) || pending === t.id;
          return (
            <article key={t.id}>
              <div className="line">
                <h3>{t.name}</h3>
                <button
                  className="outline"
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
                  {busy ? "同步中" : "立即同步"}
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
              </div>
              <p>
                {source(t.source)?.path ? "NAS → 云盘" : "云盘 → NAS"}
                {" · "}
                {destinationLabel(t.source, data.sources)} →{" "}
                {destinationLabel(t.target, data.sources)}
              </p>
              <small className={"status-label " + (last?.status || "")}>
                {last && <StatusIcon status={last.status} />}
                {last ? status[last.status] + " · " + time(last) : "尚未运行"}
              </small>
              {last && !busy && (
                <small>
                  复制 {last.copied || 0} · 跳过 {last.skipped || 0} · 冲突{" "}
                  {last.conflicts || 0} · 失败 {last.failed || 0}
                </small>
              )}
              <TaskHistory id={t.id} notify={notify} />
            </article>
          );
        })}
        {editor && (
          <Editor
            sources={data.sources}
            task={editor === "new" ? undefined : editor}
            close={() => edit(undefined)}
            notify={notify}
          />
        )}
        {remove && (
          <Dialog title="删除同步任务" close={() => setRemove(undefined)}>
            <Action
              text="删除任务"
              danger
              submit={async () => {
                await api("deleteTask", { id: remove.id });
                await refresh("workspace");
                notify("已删除同步任务");
                setRemove(undefined);
              }}
            >
              <p>删除「{remove.name}」？两端文件都将保留。</p>
            </Action>
          </Dialog>
        )}
      </section>
    </main>
  );
}

function TaskHistory({ id, notify }: { id: string } & Notify) {
  const [expanded, set] = useState(false);
  return (
    <details onToggle={(e) => set(e.currentTarget.open)}>
      <summary>运行记录</summary>
      {expanded && <History taskId={id} notify={notify} />}
    </details>
  );
}
