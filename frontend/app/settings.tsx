import {
  Cloud,
  HardDrive,
  Plus,
  Pencil,
  RefreshCw,
  Trash2,
  Check,
  ArrowRightLeft,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import {
  api,
  shortSourceLabel,
  sourceLabel,
  permission,
  refresh,
  type Source,
  type Workspace,
} from "./data";
import { Action, Dialog } from "./controls";

function RootForm({ data, done }: { data: Workspace; done: () => void }) {
  const [spinning, setSpinning] = useState(false);
  const spinTimer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(spinTimer.current), []);
  const options = data.shares.filter(
    (p) => !data.sources.some((s) => s.path === p),
  );
  return (
    <Action
      text="添加目录"
      disabled={!options.length}
      submit={async (form) => {
        await api("saveRoot", { path: String(form.get("path")) });
        await refresh("workspace");
        done();
      }}
    >
      <label>
        NAS 共享目录
        <select name="path" required>
          {options.length ? (
            options.map((p) => <option key={p}>{p}</option>)
          ) : (
            <option value="">暂无可添加的共享目录</option>
          )}
        </select>
      </label>
      <small>{permission}</small>
      <button
        type="button"
        className="link"
        onClick={() => {
          setSpinning(true);
          window.clearTimeout(spinTimer.current);
          spinTimer.current = window.setTimeout(() => setSpinning(false), 550);
          void refresh("workspace");
        }}
      >
        <RefreshCw className={spinning ? "spin" : ""} />
        重新检测
      </button>
    </Action>
  );
}

function Connection({ source, done }: { source?: Source; done: () => void }) {
  return (
    <Action
      text="验证并保存"
      submit={async (form) => {
        await api("saveConnection", {
          id: source?.id,
          name: String(form.get("name")),
          url: String(form.get("url")),
          username: String(form.get("username")),
          password: String(form.get("password")),
        });
        await refresh("workspace");
        await refresh("files");
        done();
      }}
    >
      <label>
        连接名称
        <input
          name="name"
          required
          defaultValue={source?.name}
          placeholder="我的云盘"
        />
      </label>
      <label>
        完整 WebDAV 地址
        <input
          type="url"
          required
          name="url"
          defaultValue={source?.url}
          placeholder="https://cloud.example.com/dav/"
        />
      </label>
      <div className="pair">
        <label>
          用户名
          <input
            required
            name="username"
            autoComplete="username"
            defaultValue={source?.username}
          />
        </label>
        <label>
          密码
          <input
            type="password"
            name="password"
            required={!source}
            autoComplete="new-password"
            placeholder={source ? "留空保留原密码" : ""}
          />
        </label>
      </div>
      <small>
        建议使用 HTTPS。AList / OpenList
        出现重定向时，请检查存储的「本地代理」策略。
      </small>
    </Action>
  );
}

export function Setup({ data }: { data: Workspace }) {
  const nas = data.sources.find((s) => s.path);
  return (
    <main className="setup">
      <section>
        <div className="intro">
          <HardDrive />
          <ArrowRightLeft className="nudge-x" />
          <Cloud />
        </div>
        <h1>连接 NAS 与云盘</h1>
        <p>先选择共享目录，再验证 WebDAV 连接。</p>
        <div className="steps">
          <b>{nas ? <Check /> : "1"}</b>选择 NAS 目录
          <i />
          <b className={!nas ? "muted" : ""}>2</b>添加 WebDAV
        </div>
        {nas ? (
          <>
            <div className="chosen">
              <HardDrive />
              {sourceLabel(nas)}
            </div>
            <Connection done={() => {}} />
          </>
        ) : (
          <RootForm data={data} done={() => {}} />
        )}
      </section>
    </main>
  );
}

export function Settings({
  data,
  close,
}: {
  data: Workspace;
  close: () => void;
}) {
  const [edit, setEdit] = useState<Source | "root" | "new" | null>(null);
  const [remove, setRemove] = useState<Source>();
  const done = () => {
    setEdit(null);
    setRemove(undefined);
  };
  return (
    <Dialog title="数据源设置" close={close} drawer>
      {remove ? (
        <Action
          danger
          text="确认移除"
          submit={async () => {
            await api("removeSource", { id: remove.id });
            await refresh("workspace");
            done();
          }}
        >
          <p>移除「{remove.name}」？此操作会保留源文件。</p>
          <button type="button" onClick={done}>
            取消
          </button>
        </Action>
      ) : edit ? (
        <>
          <button className="link" onClick={done}>
            ‹ 返回数据源
          </button>
          {edit === "root" ? (
            <RootForm data={data} done={done} />
          ) : (
            <Connection
              source={edit === "new" ? undefined : edit}
              done={done}
            />
          )}
        </>
      ) : (
        <>
          {[true, false].map((local) => (
            <section key={String(local)}>
              <div className="line">
                <h3>{local ? "NAS 共享目录" : "WebDAV 连接"}</h3>
                <button
                  className="outline"
                  onClick={() => setEdit(local ? "root" : "new")}
                >
                  <Plus />
                  添加
                </button>
              </div>
              {data.sources
                .filter((s) => !!s.path === local)
                .map((s) => (
                  <div className="item" key={s.id}>
                    {local ? <HardDrive /> : <Cloud />}
                    <div>
                      <strong title={sourceLabel(s)}>
                        {shortSourceLabel(s)}
                      </strong>
                      <small>{s.path || s.url}</small>
                    </div>
                    {!local && (
                      <button title="编辑连接" onClick={() => setEdit(s)}>
                        <Pencil />
                      </button>
                    )}
                    <button title="移除" onClick={() => setRemove(s)}>
                      <Trash2 />
                    </button>
                  </div>
                ))}
              {local && <small>{permission}</small>}
            </section>
          ))}
        </>
      )}
    </Dialog>
  );
}
