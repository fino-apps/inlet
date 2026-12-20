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
  X,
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
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
const fullTime = (j: Job) =>
  new Date(Number(j.updated)).toLocaleString("zh-CN", {
    dateStyle: "short",
    timeStyle: "short",
  });
function baseName(name?: string) {
  return name?.includes("/")
    ? name.split("/").filter(Boolean).at(-1) || name
    : name || "已移除";
}
function pathParts(path?: string) {
  if (!path || path === ".") return [];
  return path.split("/").filter(Boolean);
}
function formatTransferRoute(j: Job) {
  const srcBase = baseName(j.sourceName);
  const dstBase = baseName(j.targetName);
  const srcParts = pathParts(j.source.path);
  const dstParts = pathParts(j.target.path);
  const srcLeaf = srcParts.at(-1);
  const dstLeaf = dstParts.at(-1);
  if (srcLeaf && dstLeaf && srcLeaf === dstLeaf) {
    const srcParent = srcParts.at(-2);
    const dstParent = dstParts.at(-2);
    return {
      from: srcParent ? srcBase + " / " + srcParent : srcBase,
      to: dstParent ? dstBase + " / " + dstParent : dstBase,
      itemName: srcLeaf,
    };
  }
  return {
    from: srcLeaf ? srcBase + " / " + srcLeaf : srcBase,
    to: dstLeaf ? dstBase + " / " + dstLeaf : dstBase,
    itemName: "",
  };
}
function summaryCounts(j: Job) {
  const parts: string[] = [];
  if (j.copied) parts.push(j.copied + " 项已传");
  if (j.skipped) parts.push(j.skipped + " 项跳过");
  if (j.conflicts) parts.push(j.conflicts + " 项冲突");
  if (j.failed) parts.push(j.failed + " 项失败");
  return parts.length ? parts.join(" · ") : "0 项";
}
function fullCounts(j: Job) {
  return (
    (j.copied || 0) +
    " 项已传 · " +
    (j.skipped || 0) +
    " 项跳过 · " +
    (j.conflicts || 0) +
    " 项冲突 · " +
    (j.failed || 0) +
    " 项失败"
  );
}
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
      {jobs.map((j) => {
        const fullRoute =
          label(j.source, j.sourceName) + " → " + label(j.target, j.targetName);
        const route = formatTransferRoute(j);
        const showItemName =
          !!route.itemName &&
          !(j.status === "running" && j.current === route.itemName);
        return (
          <article className="panel-item history-item" key={j.id}>
            <div className="history-top">
              <span className={"status-badge " + j.status}>
                <StatusIcon status={j.status} />
                {status[j.status]}
              </span>
              <span className="count-chip" title={fullCounts(j)}>
                {j.retryOf && <span title={j.retryOf}>重试 · </span>}
                {summaryCounts(j)}
              </span>
              <small className="history-time" title={fullTime(j)}>
                {time(j)}
              </small>
              <span className="row-actions history-actions">
                {active(j) ? (
                  <button
                    className="history-text-btn"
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
                        title="重试"
                        aria-label="重试"
                        disabled={!!pending}
                        onClick={() => act(j.id, "retryTransfer")}
                      >
                        <RotateCcw
                          className={
                            isActing(j.id, "retryTransfer") ? "spin" : ""
                          }
                        />
                      </button>
                    )}
                    <button
                      title="清理记录"
                      aria-label="清理记录"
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
              </span>
            </div>
            <div className="history-route" title={fullRoute}>
              <span className="history-route-part">{route.from}</span>
              <span className="history-route-arrow" aria-hidden="true">
                →
              </span>
              <span className="history-route-part">{route.to}</span>
            </div>
            {showItemName && (
              <small
                className="truncate history-item-name"
                title={route.itemName}
              >
                {route.itemName}
              </small>
            )}
            {j.status === "running" && (
              <>
                <div className="history-progress-meta">
                  <small
                    className="truncate"
                    title={j.current || "根目录"}
                  >
                    {phases[j.phase || "scan"]} · {j.current || "根目录"}
                  </small>
                  {Number(j.fileSize) > 0 && (
                    <small className="history-progress-size">
                      {size(Number(j.fileBytes || 0))} /{" "}
                      {size(Number(j.fileSize))}
                    </small>
                  )}
                </div>
                <progress
                  aria-label="当前文件传输进度"
                  max={Number(j.fileSize) || 1}
                  value={
                    Number(j.fileSize) ? Number(j.fileBytes || 0) : undefined
                  }
                />
              </>
            )}
            {!!j.details?.length && (
              <details>
                <summary>查看详情（{j.details.length}）</summary>
                {j.details.map((d, i) => (
                  <p key={i}>{d}</p>
                ))}
              </details>
            )}
          </article>
        );
      })}
    </>
  );
}

export function History({
  taskId = "",
  taskName = "",
  onClearTask,
  clearOpen = false,
  onCloseClear,
  notify,
}: {
  taskId?: string;
  taskName?: string;
  onClearTask?: () => void;
  clearOpen?: boolean;
  onCloseClear?: () => void;
} & Notify) {
  const [pages, setPages] = useState([""]);
  useEffect(() => {
    setPages([""]);
  }, [taskId]);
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
  const jobs =
    current && !items.some((j) => j.id === current.id)
      ? [current, ...items]
      : items;
  const showBar = pages.length > 1 || !!next;
  return (
    <>
      {taskId && onClearTask && (
        <div className="filter-chip">
          <span>任务：{taskName || taskId}</span>
          <button
            type="button"
            title="查看全部记录"
            aria-label="清除任务筛选"
            onClick={onClearTask}
          >
            <X />
          </button>
        </div>
      )}
      {showBar && (
        <div className="line">
          <span>第 {pages.length} 页</span>
          {pages.length > 1 && (
            <button onClick={() => setPages(pages.slice(0, -1))}>上一页</button>
          )}
          {next && (
            <button onClick={() => setPages([...pages, next])}>下一页</button>
          )}
        </div>
      )}
      <HistoryList jobs={jobs} notify={notify} />
      {clearOpen && onCloseClear && (
        <Dialog title="清理传输历史" close={onCloseClear}>
          <Action
            danger
            text="确认清理"
            submit={async () => {
              await api("clearTransfer", { finished: true });
              setPages([""]);
              onCloseClear();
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
