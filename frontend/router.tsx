import { FolderOpen, RefreshCw } from "lucide-react";

export function Navigation({
  ready,
  files,
  show,
}: {
  ready?: boolean;
  files: boolean;
  show: (files: boolean) => void;
}) {
  return (
    <nav>
      <button disabled={!ready} aria-pressed={files} onClick={() => show(true)}>
        <FolderOpen />
        文件
      </button>
      <button
        disabled={!ready}
        aria-pressed={!files}
        onClick={() => show(false)}
      >
        <RefreshCw />
        同步任务
      </button>
    </nav>
  );
}
