import { useEffect, useState } from "react";
import {
  AlertCircle,
  AlertTriangle,
  CheckCircle2,
  CircleSlash,
  Clock,
  LoaderCircle,
  RotateCcw,
  Trash2,
} from "lucide-react";
import { active, api, label, refresh, size, useJobs, type Job } from "./data";
import { Action, Dialog, askMessage, State } from "./controls";
const phases: Record<string, string> = {
  scan: "扫描目录",
  verify_local: "校验 NAS",
  verify_remote: "校验云盘",
  transfer: "传输文件",
};
export const status: Record<string, string> = {
  running: "传输中",
  queued: "等待中",
  done: "已完成",
  canceled: "已取消",
  failed: "失败",
  interrupted: "服务中断",
  conflict: "同名冲突",
};
export const time = (j: Job) =>
  new Date(Number(j.updated)).toLocaleString("zh-CN", {
    dateStyle: "short",
    timeStyle: "short",
  });
type Notify = { notify: (msg: string) => void };

export function StatusIcon({ status: state }: { status: string }) {
  switch (state) {
    case "running":
      return <LoaderCircle className="spin" />;
    case "queued":
      return <Clock />;
    case "done":
      return <CheckCircle2 />;
    case "failed":
    case "interrupted":
      return <AlertCircle />;
    case "conflict":
      return <AlertTriangle />;
    case "canceled":
      return <CircleSlash />;
    default:
      return null;
  }
}

type TransferAction = "cancelTransfer" | "retryTransfer" | "clearTransfer";

function HistoryList({ jobs, notify }: { jobs: Job[] } & Notify) {
  const [pending, set] = useState<{ id: string; key: TransferAction } | null>(
    null,
  );
  async function act(id: string, key: TransferAction) {
    set({ id, key });
    try {
      await api(key, { id });
      await refresh("jobs");
      if (key === "cancelTransfer") notify("已请求取消传输");
      if (key === "retryTransfer") notify("已重新加入传输队列");
      if (key === "clearTransfer") notify("已清理记录");
    } catch (e) {
      notify(askMessage(e));
    } finally {
      set(null);
    }
  }
  const isActing = (id: string, key: TransferAction) =>
    pending?.id === id && pending.key === key;
  if (!jobs.length) return <State text="暂无传输记录" />;
  return (
    <>
      {jobs.map((j) => (
        <article key={j.id}>
          <div className="line">
            <strong className={"status-label " + j.status}>
              <StatusIcon status={j.status} />
              {status[j.status]}
            </strong>
            <small>
              {j.source.path === "."
                ? j.sourceName
                : j.source.path.split("/").at(-1)}{" "}
              · {time(j)}
            </small>
            {active(j) ? (
              <button
                disabled={!!pending}
                onClick={() => act(j.id, "cancelTransfer")}
              >
                {isActing(j.id, "cancelTransfer") && (
                  <LoaderCircle className="spin" />
                )}
                取消
              </button>
            ) : (
              <>
                {j.status !== "done" && (
                  <button
                    disabled={!!pending}
                    onClick={() => act(j.id, "retryTransfer")}
                  >
                    <RotateCcw
                      className={isActing(j.id, "retryTransfer") ? "spin" : ""}
                    />
                    重试
                  </button>
                )}
                <button
                  title="清理记录"
                  disabled={!!pending}
                  onClick={() => act(j.id, "clearTransfer")}
                >
                  {isActing(j.id, "clearTransfer") ? (
                    <LoaderCircle className="spin" />
                  ) : (
                    <Trash2 />
                  )}
                </button>
              </>
            )}
          </div>
          <div>
            {label(j.source, j.sourceName)} → {label(j.target, j.targetName)}
          </div>
          {j.status === "running" && (
            <>
              <small>
                {phases[j.phase || "scan"]} · {j.current || "根目录"}{" "}
                {Number(j.fileSize) > 0 && (
                  <>
                    {size(Number(j.fileBytes || 0))} /{" "}
                    {size(Number(j.fileSize))}
                  </>
                )}
              </small>
              <progress
                aria-label="当前文件传输进度"
                max={Number(j.fileSize) || 1}
                value={
                  Number(j.fileSize) ? Number(j.fileBytes || 0) : undefined
                }
              />
            </>
          )}
          <small>
            {j.retryOf && <span title={j.retryOf}>重试 · </span>}复制{" "}
            {j.copied || 0}　跳过 {j.skipped || 0}　冲突 {j.conflicts || 0}
            {"　"}失败 {j.failed || 0}
          </small>
          {!!j.details?.length && (
            <details>
              <summary>查看详情</summary>
              {j.details.map((d, i) => (
                <p key={i}>{d}</p>
              ))}
            </details>
          )}
        </article>
      ))}
    </>
  );
}

export function History({ taskId = "", notify }: { taskId?: string } & Notify) {
  const [pages, setPages] = useState([""]);
  const [clear, setClear] = useState(false);
  const { data, error, refetch } = useJobs(pages.at(-1), taskId);
  const items = data?.transfers ?? [];
  useEffect(() => {
    if (data && pages.length > 1 && items.length === 0 && !data.nextBefore) {
      setPages((prev) => prev.slice(0, -1));
    }
  }, [data, pages.length, items.length]);
  if (error || !data) return <State error={error} retry={refetch} />;
  const next = data.nextBefore;
  const current = !taskId && pages.length === 1 ? data.running : undefined;
  const jobs = current
    ? [current, ...items.filter((j) => j.id !== current.id)]
    : items;
  const hasFinished = jobs.some((j) => !active(j));
  const showBar =
    pages.length > 1 ||
    !!next ||
    (!taskId && (hasFinished || pages.length > 1));
  return (
    <>
      {showBar && (
        <div className="line">
          <span>
            {pages.length > 1 || !!next ? `第 ${pages.length} 页` : ""}
          </span>
          {pages.length > 1 && (
            <button onClick={() => setPages(pages.slice(0, -1))}>上一页</button>
          )}
          {next && (
            <button onClick={() => setPages([...pages, next])}>下一页</button>
          )}
          {!taskId && hasFinished && (
            <button onClick={() => setClear(true)}>清理已结束记录</button>
          )}
        </div>
      )}
      <HistoryList jobs={jobs} notify={notify} />
      {clear && (
        <Dialog title="清理传输历史" close={() => setClear(false)}>
          <Action
            danger
            text="确认清理"
            submit={async () => {
              await api("clearTransfer", { finished: true });
              setPages([""]);
              setClear(false);
              await refresh("jobs");
            }}
          >
            <p>
              将移除全部已结束的传输与同步记录，包括失败和中断的重试入口。文件和活动任务会保留。
            </p>
          </Action>
        </Dialog>
      )}
    </>
  );
}
