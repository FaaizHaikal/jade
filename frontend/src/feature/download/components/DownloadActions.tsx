import { ReactNode, useEffect, useRef, useState } from "react";
import { DownloadStatus } from "../../../../bindings/jade/internal/constant";
import {
  MoreHorizontal,
  Pause,
  Play,
  X,
  RotateCw,
  ExternalLink,
  FolderOpen,
  Copy,
  Trash,
  Trash2,
} from "lucide-react";
import { DownloadService } from "../../../../bindings/jade/internal/jade/service";

type DownloadActionsProps = {
  id: string;
  status: DownloadStatus;
  onChanged?: () => void;
};

type MenuItem =
  | {
      type: "action";
      label: string;
      icon: ReactNode;
      onClick?: () => void;
      danger?: boolean;
    }
  | { type: "separator" };

function DownloadActions({ id, status, onChanged }: DownloadActionsProps) {
  const [menuOpen, setMenuOpen] = useState(false);
    const [busy, setBusy] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!menuOpen) return;
    const onPointerDown = (e: PointerEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setMenuOpen(false);
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [menuOpen]);

const closeAnd = (fn?: () => void) => () => {
  setMenuOpen(false);
  fn?.();
};

  const isActive = status === DownloadStatus.DownloadStatusDownloading;
  const isPaused = status === DownloadStatus.DownloadStatusPaused;
  const isDone = status === DownloadStatus.DownloadStatusCompleted;
  const isFailed = status === DownloadStatus.DownloadStatusFailed;
  const isCancelled = status === DownloadStatus.DownloadStatusCancelled;
  const isQueued = status === DownloadStatus.DownloadStatusQueued;

  async function run(fn: () => Promise<void>) {
    if (busy) return;
    setBusy(true);
    try {
      await fn();
      onChanged?.();
    } catch (e) {
      console.error(e);
    } finally {
      setBusy(false);
    }
  }

  const handlePause = () => run(() => DownloadService.PauseDownload(id));
  const handleResume = () => run(() => DownloadService.ResumeDownload(id));

  // Build the overflow menu based on status
  const menuItems: MenuItem[] = [];
  const copyUrl: MenuItem = {
    type: "action",
    label: "Copy URL",
    icon: <Copy size={14} />,
    // onClick: handleCopyUrl,
  };
  const sep: MenuItem = { type: "separator" };
  const removeHistory: MenuItem = {
    type: "action",
    label: "Remove from history",
    icon: <Trash size={14} />,
    // onClick: () => onRemove?.(item.id),
  };

  if (isDone) {
    menuItems.push(
      {
        type: "action",
        label: "Download again",
        icon: <RotateCw size={14} />,
        // onClick: () => onRetry?.(item.id),
      },
      sep,
      copyUrl,
      sep,
      removeHistory,
      {
        type: "action",
        label: "Delete file…",
        icon: <Trash2 size={14} />,
        // onClick: handleDeleteFile,
        danger: true,
      },
    );
  } else if (isFailed || isCancelled) {
    menuItems.push(copyUrl, sep, removeHistory);
  } else {
    // downloading / paused / queued
    menuItems.push(copyUrl);
  }

  return (
    <div className="dl-actions">
      {isActive && (
        <button
          className="dl-icon-btn"
          title="Pause"
          aria-label="Pause"
          onClick={() => handlePause()}
        >
          <Pause size={14} />
        </button>
      )}

      {isPaused && (
        <button
          className="dl-icon-btn"
          title="Resume"
          aria-label="Resume"
          onClick={() => handleResume()}
        >
          <Play size={14} />
        </button>
      )}

      {(isActive || isPaused || isQueued) && (
        <button
          className="dl-icon-btn dl-icon-btn--danger"
          title="Cancel"
          aria-label="Cancel"
          // onClick={() => onCancel?.(item.id)}
        >
          <X size={14} />
        </button>
      )}

      {isDone && (
        <>
          <button
            className="dl-icon-btn"
            title="Open file"
            aria-label="Open file"
            // onClick={() => onOpen?.(item.id)}
          >
            <ExternalLink size={14} />
          </button>
          <button
            className="dl-icon-btn"
            title="Show in folder"
            aria-label="Show in folder"
            // onClick={() => onShowInFolder?.(item.id)}
          >
            <FolderOpen size={14} />
          </button>
        </>
      )}

      {isFailed && (
        <button
          className="dl-icon-btn"
          title="Retry"
          aria-label="Retry"
          // onClick={() => onRetry?.(item.id)}
        >
          <RotateCw size={14} />
        </button>
      )}

      {isCancelled && (
        <button
          className="dl-icon-btn"
          title="Download again"
          aria-label="Download again"
          // onClick={() => onRetry?.(item.id)}
        >
          <RotateCw size={14} />
        </button>
      )}

      <div className="dl-menu-wrap" ref={menuRef}>
        <button
          className="dl-icon-btn"
          title="More options"
          aria-label="More options"
          aria-haspopup="menu"
          aria-expanded={menuOpen}
          onClick={() => setMenuOpen((v) => !v)}
        >
          <MoreHorizontal size={14} />
        </button>

        {menuOpen && (
          <div className="dl-menu" role="menu">
            {menuItems.map((mi, i) =>
              mi.type === "separator" ? (
                <div key={i} className="dl-menu-sep" role="separator" />
              ) : (
                <button
                  key={i}
                  className={`dl-menu-item${mi.danger ? " dl-menu-item--danger" : ""}`}
                  role="menuitem"
                  onClick={closeAnd(mi.onClick)}
                >
                  <span className="dl-menu-icon">{mi.icon}</span>
                  <span>{mi.label}</span>
                </button>
              ),
            )}
          </div>
        )}
      </div>
    </div>
  );
}

export default DownloadActions;
