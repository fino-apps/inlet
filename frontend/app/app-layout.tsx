import { ThemeToggle } from "./theme-toggle";
import { useState, useEffect, useRef } from "react";

import {
  AlertCircle,
  ArrowLeftRight,
  Repeat2,
  Settings as SettingsIcon,
  X,
} from "lucide-react";
import { refresh, useWorkspace, useJobs } from "./data";
import { Setup, Settings } from "./settings";
import { Files } from "./home-page";
import { Tasks } from "./tasks";
import { History } from "./history";
import { State } from "./controls";

type SidePanel = "transfers" | "tasks" | "settings" | null;
type TaskFilter = { id: string; name: string } | null;

const panelTitles: Record<Exclude<SidePanel, null>, string> = {
  transfers: "传输活动",
  tasks: "同步任务",
  settings: "数据源设置",
};

export function App() {
  const { data, error, refetch } = useWorkspace(),
    jobs = useJobs();
  const [panel, setPanel] = useState<SidePanel>(null);
  const [taskFilter, setTaskFilter] = useState<TaskFilter>(null);
  const [clearHistoryOpen, setClearHistoryOpen] = useState(false);
  const [newTaskOpen, setNewTaskOpen] = useState(false);
  const [toast, setToast] = useState<{
    text: string;
    action?: { label: string; run: () => void };
  } | null>(null);
  const notify = (text: string, action?: { label: string; run: () => void }) =>
    setToast({ text, action });
  const openActivity = () => {
    setTaskFilter(null);
    setPanel("transfers");
    setToast(null);
  };
  const togglePanel = (next: Exclude<SidePanel, null>) => {
    setNewTaskOpen(false);
    setClearHistoryOpen(false);
    if (next === "transfers" && panel !== "transfers") {
      setTaskFilter(null);
    }
    setPanel((prev) => (prev === next ? null : next));
  };
  const ready =
    data?.sources.some((s) => s.path) && data.sources.some((s) => s.url);
  const transfers = jobs.data?.transfers ?? [],
    count = jobs.data?.activeCount ?? 0;
  const hasFinishedTransfers =
    transfers.some((j) => j.status !== "running" && j.status !== "queued") ||
    !!jobs.data?.nextBefore;
  const hasIssues =
    jobs.error ||
    transfers.some((j) =>
      ["failed", "conflict", "interrupted"].includes(j.status),
    );
  const previous = useRef<string | null>(null);
  useEffect(() => {
    if (!jobs.data) return;
    const id = jobs.data.completionId || "";
    if (previous.current !== null && id && previous.current !== id) {
      refresh("files");
      if (
        ["failed", "conflict", "interrupted"].includes(
          jobs.data.completionStatus || "",
        )
      )
        notify("传输未全部完成，请在「传输」中查看详情", {
          label: "查看",
          run: openActivity,
        });
    }
    previous.current = id;
  }, [jobs.data]);
  useEffect(() => {
    if (!toast) return;
    const id = setTimeout(() => setToast(null), toast.action ? 5200 : 3600);
    return () => clearTimeout(id);
  }, [toast]);
  useEffect(() => {
    if (!panel) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !document.querySelector("dialog[open]")) {
        setPanel(null);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [panel]);
  const notifyWithActivity = (text: string, action?: "activity") =>
    notify(
      text,
      action === "activity" ? { label: "查看", run: openActivity } : undefined,
    );
  return (
    <>
      <header>
        <div className="brand">
          <img src="./icon_128.png" alt="" />
          <strong>Inlet</strong>
        </div>
        <div className="tools">
          <button
            title="传输活动"
            aria-label={hasIssues ? "传输活动，有异常" : "传输活动"}
            aria-expanded={panel === "transfers"}
            onClick={() => togglePanel("transfers")}
          >
            <ArrowLeftRight className={count > 0 ? "pulse-transfer" : ""} />
            <span>传输活动</span>
            {hasIssues && <AlertCircle className="red" />}
            {count > 0 && <b>{count}</b>}
          </button>
          <button
            title="同步任务"
            aria-label="同步任务"
            disabled={!ready}
            aria-expanded={panel === "tasks"}
            onClick={() => togglePanel("tasks")}
          >
            <Repeat2 />
            <span>同步任务</span>
          </button>
          <span className="tool-divider" aria-hidden="true" />
          <button
            title="设置"
            aria-label="设置"
            disabled={!data}
            aria-expanded={panel === "settings"}
            onClick={() => togglePanel("settings")}
          >
            <SettingsIcon />
          </button>
          <ThemeToggle />
        </div>
      </header>
      <div className="shell-body">
        {!data ? (
          <main>
            <State error={error} retry={refetch} />
          </main>
        ) : !ready ? (
          <Setup data={data} />
        ) : (
          <div className="workspace">
            <Files sources={data.sources} notify={notifyWithActivity} />
          </div>
        )}
        {panel && data && (
          <aside className="side-panel" aria-label={panelTitles[panel]}>
            <div className="side-panel-head">
              <div>
                <h2>{panelTitles[panel]}</h2>
                {panel === "transfers" && (
                  <small>
                    {count > 0 ? count + " 项进行中 · " : ""}
                    关闭窗口后继续传输
                  </small>
                )}
                {panel === "tasks" && data && (
                  <small>{data.tasks.length} 个同步任务</small>
                )}
                {panel === "settings" && data && (
                  <small>{data.sources.length} 个已配置数据源</small>
                )}
              </div>
              {panel === "transfers" && !taskFilter && hasFinishedTransfers && (
                <button
                  type="button"
                  className="outline head-action"
                  onClick={() => setClearHistoryOpen(true)}
                >
                  清理已结束
                </button>
              )}
              {panel === "tasks" && ready && (
                <button
                  type="button"
                  className="outline head-action"
                  onClick={() => setNewTaskOpen(true)}
                >
                  新建任务
                </button>
              )}
              <button
                type="button"
                title="收起"
                aria-label="收起"
                onClick={() => setPanel(null)}
              >
                <X />
              </button>
            </div>
            <div className="side-panel-body">
              {panel === "transfers" &&
                (jobs.error || jobs.isPending ? (
                  <State error={jobs.error} retry={jobs.refetch} />
                ) : (
                  <History
                    taskId={taskFilter?.id || ""}
                    taskName={taskFilter?.name || ""}
                    onClearTask={() => setTaskFilter(null)}
                    clearOpen={clearHistoryOpen}
                    onCloseClear={() => setClearHistoryOpen(false)}
                    notify={notify}
                  />
                ))}
              {panel === "tasks" && ready && (
                <Tasks
                  data={data}
                  jobs={jobs.data?.latestTasks ?? []}
                  notify={notifyWithActivity}
                  createOpen={newTaskOpen}
                  onCloseCreate={() => setNewTaskOpen(false)}
                  onViewHistory={(id, name) => {
                    setTaskFilter({ id, name });
                    setPanel("transfers");
                  }}
                />
              )}
              {panel === "settings" && (
                <Settings data={data} close={() => setPanel(null)} />
              )}
            </div>
          </aside>
        )}
      </div>
      {toast && (
        <div className="toast" role="status">
          <span>{toast.text}</span>
          {toast.action && (
            <button type="button" onClick={toast.action.run}>
              {toast.action.label}
            </button>
          )}
        </div>
      )}
    </>
  );
}
