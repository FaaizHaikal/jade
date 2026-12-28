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
import { DialogService, DownloadService } from "../../../../bindings/jade/internal/jade/service";
import ConfirmationDialog from "../../../shared/components/ConfirmationDialog";

type DownloadActionsProps = {
  id: string;
  url: string;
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

function DownloadActions({ id, url, status, onChanged }: DownloadActionsProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [cancelOpen, setCancelOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [slotOpen, setSlotOpen] = useState(false);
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

  async function runBusy(fn: () => Promise<void>) {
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

  async function run(fn: () => Promise<void>) {
    try {
      await fn();
    } catch (e) {
      console.error(e)
    }
  }

    const handleCopyUrl = async () => {
    try {
      await navigator.clipboard.writeText(url);
    } catch (e) {
      console.error(e);
    }
  };

  const handlePause = () => runBusy(() => DownloadService.PauseDownload(id));
  const handleResume = async () => {
    if (busy) return;
    setBusy(true);
    try {
      const canStart = await DownloadService.CanStartDownload(id);
      if (!canStart) {
        setSlotOpen(true);
        return;
      }
      try {
        await DownloadService.ResumeDownload(id);
      } catch {
        const stillCanStart = await DownloadService.CanStartDownload(id);
        if (!stillCanStart) {
          setSlotOpen(true);
          return;
        }
        throw new Error("Failed to resume download");
      }
      onChanged?.();
    } catch (error) {
      console.error(error);
    } finally {
      setBusy(false);
    }
  };
  const handleCancel = () => runBusy(async () => {
    await DownloadService.CancelDownload(id);
    setCancelOpen(false);
  });
  const handleRetry = () => runBusy(() => DownloadService.RetryDownload(id));
  const handleRemoveHistory = () => runBusy(() => DownloadService.RemoveDownloadHistory(id));
  const handleDelete = () => runBusy(async () => {
    await DownloadService.DeleteDownload(id);
    setDeleteOpen(false);
  });

  const handleOpenFile  = () => run(() => DialogService.OpenFile(id));
  const handleOpenFolder  = () => run(() => DialogService.OpenDirectory(id));

  // Build the overflow menu based on status
  const menuItems: MenuItem[] = [];
  const copyUrl: MenuItem = {
    type: "action",
    label: "Copy URL",
    icon: <Copy size={14} />,
    onClick: handleCopyUrl,
  };
  const sep: MenuItem = { type: "separator" };
  const removeHistory: MenuItem = {
    type: "action",
    label: "Remove from history",
    icon: <Trash size={14} />,
    onClick: handleRemoveHistory,
  };

  if (isDone) {
    menuItems.push(
      sep,
      copyUrl,
      sep,
      removeHistory,
      {
        type: "action",
        label: "Delete file…",
        icon: <Trash2 size={14} />,
        onClick: () => setDeleteOpen(true),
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

      {(isPaused || isQueued) && (
        <button
          className="dl-icon-btn"
          title={isQueued ? "Start" : "Resume"}
          aria-label={isQueued ? "Start" : "Resume"}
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
          onClick={() => setCancelOpen(true)}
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
            onClick={() => handleOpenFile()}
          >
            <ExternalLink size={14} />
          </button>
          <button
            className="dl-icon-btn"
            title="Show in folder"
            aria-label="Show in folder"
            onClick={() => handleOpenFolder()}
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
          onClick={handleRetry}
        >
          <RotateCw size={14} />
        </button>
      )}

      {isCancelled && (
        <button
          className="dl-icon-btn"
          title="Download again"
          aria-label="Download again"
          onClick={handleRetry}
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
      <ConfirmationDialog
        open={cancelOpen}
        title="Cancel download?"
        description="The partially downloaded file and download progress will be removed."
        confirmLabel="Cancel download"
        danger
        busy={busy}
        onConfirm={handleCancel}
        onClose={() => setCancelOpen(false)}
      />
      <ConfirmationDialog
        open={deleteOpen}
        title="Delete downloaded file?"
        description="This deletes the file and removes it from download history."
        confirmLabel="Delete"
        danger
        busy={busy}
        onConfirm={handleDelete}
        onClose={() => setDeleteOpen(false)}
      />
      <ConfirmationDialog
        open={slotOpen}
        title="Download limit reached"
        description="The maximum concurrent download limit is full. Stop another download or change the limit in settings."
        confirmLabel="Okay"
        busy={busy}
        hideCancel
        onConfirm={() => setSlotOpen(false)}
        onClose={() => setSlotOpen(false)}
      />
    </div>
  );
}

export default DownloadActions;
