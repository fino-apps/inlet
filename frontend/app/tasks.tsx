import { useRows } from "./virtual";
import { useState } from "react";
import {
  ChevronRight,
  Folder,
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
  child,
  label,
  shortSourceLabel,
  sourceLabel,
  refresh,
  useFiles,
  type Task,
  type Place,
  type Source,
  type Job,
  type Workspace,
} from "./data";
import { Dialog, Action, Crumbs, State, askMessage } from "./controls";

import { History, status, StatusIcon, time } from "./history";
type Notify = { notify: (msg: string, action?: "activity") => void };
function Picker({
  options,
  loc,
  change,
}: {
  options: Source[];
  loc: Place;
  change: (p: Place) => void;
}) {
  const files = useFiles(loc);
  const dirs = files.data?.filter((f) => f.directory);
  const rows = useRows(dirs?.length ?? 0, 38);
  return (
    <div className="picker">
      <select
        aria-label="数据源"
        title={
          options.find((s) => s.id === loc.sourceId)
            ? sourceLabel(options.find((s) => s.id === loc.sourceId)!)
            : undefined
        }
        value={loc.sourceId}
        onChange={(e) => change(root(e.target.value))}
      >
        {options.map((s) => (
          <option key={s.id} value={s.id}>
            {shortSourceLabel(s)}
          </option>
        ))}
      </select>
      <Crumbs loc={loc} change={change} />
      <div ref={rows.ref}>
        {files.error || files.isPending ? (
          <State error={files.error} retry={files.refetch} />
        ) : dirs?.length ? (
          <div style={rows.style}>
            {rows.items.map(({ index, start }) => {
              const f = dirs[index];
              return (
                <button
                  type="button"
                  key={f.name}
                  title={f.name}
                  data-index={index}
                  style={{ position: "absolute", top: start, height: 38 }}
                  onKeyDown={(e) => {
                    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                      e.preventDefault();
                      rows.focus(
                        Math.min(
                          dirs.length - 1,
                          Math.max(0, index + (e.key === "ArrowDown" ? 1 : -1)),
                        ),
                      );
                    }
                  }}
                  onClick={() => change(child(loc, f.name))}
                >
                  <Folder />
                  <span className="dirname">{f.name}</span>
                  <ChevronRight />
                </button>
              );
            })}
          </div>
        ) : (
          <small>无子目录，使用当前目录</small>
        )}
      </div>
    </div>
  );
}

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
  return (
    <Dialog drawer title={task ? "编辑同步任务" : "新建同步任务"} close={close}>
      <Action
        text="保存任务"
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
        <small>
          单向复制新增文件，保留目标内容。同名且内容相同则跳过，其余报告冲突。
        </small>
        <strong>NAS · {upload ? "来源" : "目标"}</strong>
        <Picker loc={nas} change={left} options={roots} />
        <strong>云盘 · {upload ? "目标" : "来源"}</strong>
        <Picker loc={cloud} change={right} options={clouds} />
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
                {label(t.source, source(t.source)?.name)} →{" "}
                {label(t.target, source(t.target)?.name)}
              </p>
              <small className={"status-label " + (last?.status || "")}>
                {last && <StatusIcon status={last.status} />}
                {last ? status[last.status] + " · " + time(last) : "尚未运行"}
              </small>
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
