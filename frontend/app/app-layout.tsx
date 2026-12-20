import { ThemeToggle } from "./theme-toggle";
import { useState, useEffect, useRef } from "react";

import { Navigation } from "@/router";
import { AlertCircle, Settings2, ArrowDownUp, X } from "lucide-react";
import { refresh, useWorkspace, useJobs } from "./data";
import { Setup, Settings } from "./settings";
import { Files } from "./home-page";
import { Tasks } from "./tasks";
import { History } from "./history";
import { State } from "./controls";

export function App() {
  const { data, error, refetch } = useWorkspace(),
    jobs = useJobs();
  const [files, show] = useState(true),
    [settings, configure] = useState(false),
    [activity, toggle] = useState(false);
  const [toast, setToast] = useState<{
    text: string;
    action?: { label: string; run: () => void };
  } | null>(null);
  const notify = (text: string, action?: { label: string; run: () => void }) =>
    setToast({ text, action });
  const openActivity = () => {
    toggle(true);
    setToast(null);
  };
  const ready =
    data?.sources.some((s) => s.path) && data.sources.some((s) => s.url);
  const transfers = jobs.data?.transfers ?? [],
    count = jobs.data?.activeCount ?? 0;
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
  return (
    <>
      <header>
        <div className="brand">
          <img src="./icon_128.png" alt="" />
          <strong>Inlet</strong>
        </div>
        <Navigation ready={ready} files={files} show={show} />
        <div className="tools">
          <button
            title="传输活动"
            aria-label={hasIssues ? "传输活动，有异常" : "传输活动"}
            className={hasIssues ? "red" : ""}
            aria-expanded={activity}
            onClick={() => toggle(!activity)}
          >
            <ArrowDownUp className={count > 0 ? "pulse-transfer" : ""} />
            <span>传输</span>
            {hasIssues && <AlertCircle />}
            {count > 0 && <b>{count}</b>}
          </button>
          <button title="设置" disabled={!data} onClick={() => configure(true)}>
            <Settings2 />
          </button>
          <ThemeToggle />
        </div>
      </header>
      {!data ? (
        <main>
          <State error={error} retry={refetch} />
        </main>
      ) : !ready ? (
        <Setup data={data} />
      ) : (
        <>
          <div className="workspace" hidden={!files}>
            <Files
              sources={data.sources}
              notify={(text, action) =>
                notify(
                  text,
                  action === "activity"
                    ? { label: "查看", run: openActivity }
                    : undefined,
                )
              }
            />
          </div>
          {!files && (
            <Tasks
              data={data}
              jobs={jobs.data?.latestTasks ?? []}
              notify={(text, action) =>
                notify(
                  text,
                  action === "activity"
                    ? { label: "查看", run: openActivity }
                    : undefined,
                )
              }
            />
          )}
        </>
      )}
      {activity && (
        <aside aria-label="传输活动">
          <div className="line">
            <h2>传输活动</h2>
            <small>
              {count > 0 ? count + " 项进行中 · " : ""}关闭窗口后继续传输
            </small>
            <button title="收起" onClick={() => toggle(false)}>
              <X />
            </button>
          </div>
          <div>
            {jobs.error || jobs.isPending ? (
              <State error={jobs.error} retry={jobs.refetch} />
            ) : (
              <History notify={notify} />
            )}
          </div>
        </aside>
      )}
      {settings && data && (
        <Settings data={data} close={() => configure(false)} />
      )}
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
