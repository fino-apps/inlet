import {
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
  type FormEvent,
} from "react";
import { X, LoaderCircle, ChevronRight } from "lucide-react";
import type { Place } from "./data";
export function Dialog({
  title,
  close,
  children,
  drawer = false,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
  drawer?: boolean;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = ref.current!;
    const trigger = document.activeElement;
    el.showModal();
    el.querySelector<HTMLInputElement>("[data-initial-focus]")?.select();
    return () => {
      el.close();
      if (trigger instanceof HTMLElement)
        trigger.focus({ preventScroll: true });
    };
  }, []);
  return (
    <dialog
      ref={ref}
      aria-label={title}
      className={drawer ? "drawer" : ""}
      onCancel={(e) => {
        e.preventDefault();
        close();
      }}
    >
      <div className="line">
        <h2>{title}</h2>
        <button aria-label="关闭" title="关闭" onClick={close}>
          <X />
        </button>
      </div>
      {children}
    </dialog>
  );
}
export function Action({
  children,
  submit,
  text,
  danger = false,
  disabled = false,
}: {
  children?: ReactNode;
  submit: (data: FormData) => Promise<void>;
  text: string;
  danger?: boolean;
  disabled?: boolean;
}) {
  const [pending, setPending] = useState(false),
    [error, setError] = useState("");
  async function send(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (pending) return;
    setPending(true);
    setError("");
    try {
      await submit(new FormData(e.currentTarget));
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setPending(false);
    }
  }
  return (
    <form onSubmit={send}>
      <fieldset disabled={pending}>
        {children}
        {error && <p role="alert">{error}</p>}
        <button
          type="submit"
          className={danger ? "danger" : "primary"}
          disabled={disabled}
        >
          {pending && <LoaderCircle className="spin" />}
          {text}
        </button>
      </fieldset>
    </form>
  );
}
export function Crumbs({
  loc,
  change,
}: {
  loc: Place;
  change: (p: Place) => void;
}) {
  const parts = loc.path === "." ? [] : loc.path.split("/");
  const go = (i: number) =>
    change({ ...loc, path: parts.slice(0, i).join("/") || "." });
  return (
    <div className="crumbs" aria-label="当前路径">
      {["根目录", ...parts].map((s, i) =>
        parts.length > 2 && i > 0 && i < parts.length ? (
          i === 1 ? (
            <span key="parents">
              <ChevronRight />
              <select
                aria-label="上级路径"
                value=""
                onChange={(e) => go(Number(e.target.value))}
              >
                <option value="" disabled>
                  …
                </option>
                {parts.slice(0, -1).map((part, k) => (
                  <option key={k} value={k + 1}>
                    {part}
                  </option>
                ))}
              </select>
            </span>
          ) : null
        ) : (
          <span key={i}>
            {i > 0 && <ChevronRight />}
            <button
              type="button"
              title={i ? parts.slice(0, i).join("/") : s}
              onClick={() => go(i)}
            >
              {s}
            </button>
          </span>
        ),
      )}
    </div>
  );
}
export function State({
  error,
  retry,
  text,
}: {
  error?: Error | null;
  retry?: () => void;
  text?: string;
}) {
  return (
    <div className="state" role="status">
      {error ? (
        <>
          <p role="alert">{error.message}</p>
          <button className="outline" type="button" onClick={retry}>
            重试
          </button>
        </>
      ) : (
        text || (
          <>
            <LoaderCircle className="spin" />
            正在加载…
          </>
        )
      )}
    </div>
  );
}
export function askMessage(error: unknown) {
  return error instanceof Error ? error.message : "操作失败，请重试";
}
