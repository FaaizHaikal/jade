import { MouseEvent, useEffect, useId, useRef } from "react";
import "./confirmation-dialog.css";

type ConfirmationDialogProps = {
  open: boolean;
  title: string;
  description: string;
  confirmLabel?: string;
  cancelLabel?: string;
  danger?: boolean;
  busy?: boolean;
  hideCancel?: boolean;
  onConfirm: () => void | Promise<void>;
  onCancel?: () => void;
  onClose: () => void;
};

function ConfirmationDialog({
  open,
  title,
  description,
  confirmLabel = "Confirm",
  cancelLabel = "Cancel",
  danger = false,
  busy = false,
  hideCancel = false,
  onConfirm,
  onCancel,
  onClose,
}: ConfirmationDialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const descriptionId = useId();

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    const frame = requestAnimationFrame(() => {
      if (open && !dialog.open) {
        dialog.showModal();
      } else if (!open && dialog.open) {
        dialog.close();
      }
    });
    return () => cancelAnimationFrame(frame);
  }, [open]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    const onCancel = (event: Event) => {
      event.preventDefault();
      if (!busy) onClose();
    };
    dialog.addEventListener("cancel", onCancel);
    return () => dialog.removeEventListener("cancel", onCancel);
  }, [busy, onClose]);

  function handleBackdropClick(event: MouseEvent<HTMLDialogElement>) {
    if (busy) return;
    const rect = event.currentTarget.getBoundingClientRect();
    const inside =
      event.clientX >= rect.left &&
      event.clientX <= rect.right &&
      event.clientY >= rect.top &&
      event.clientY <= rect.bottom;
    if (!inside) onClose();
  }

  return (
    <dialog
      ref={dialogRef}
      className="confirmation-dialog"
      onClick={handleBackdropClick}
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
    >
      <div className="confirmation-dialog-content" onClick={(event) => event.stopPropagation()}>
        <div className="confirmation-dialog-header">
          <h2 id={titleId} className="confirmation-dialog-title">
            {title}
          </h2>
        </div>
        <div className="confirmation-dialog-body">
          <p id={descriptionId} className="confirmation-dialog-description">
            {description}
          </p>
        </div>
        <div className="confirmation-dialog-footer">
          {!hideCancel && (
            <button
              className="confirmation-dialog-btn-ghost"
              onClick={onCancel ?? onClose}
              disabled={busy}
            >
              {cancelLabel}
            </button>
          )}
          <button
            className={
              danger
                ? "confirmation-dialog-btn confirmation-dialog-btn-danger"
                : "confirmation-dialog-btn"
            }
            onClick={onConfirm}
            disabled={busy}
          >
            {busy ? "Working…" : confirmLabel}
          </button>
        </div>
      </div>
    </dialog>
  );
}

export default ConfirmationDialog;