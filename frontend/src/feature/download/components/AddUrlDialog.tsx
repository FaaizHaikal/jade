
import { useEffect, useRef, useState } from "react";
import {
  DownloadService,
  DialogService,
} from "../../../../bindings/jade/internal/jade/service";
import { DownloadCategory } from "../../../../bindings/jade/internal/constant";
import { ChevronDown, FolderOpen } from "lucide-react";
import { CATEGORY_OPTIONS } from "../lib/options";
import { formatBytes } from "../lib/format";
import { AddDownload } from "../../../../bindings/jade/internal/jade/dto/request";

type AddUrlDialogProps = {
  open: boolean;
  onClose: () => void;
  onAdded: () => void;
};

enum Step {
  StepAddUrl = "url",
  StepDetails = "details",
}

function defaultRequest(): AddDownload {
  return {
    url: "",
    fileName: "",
    category: DownloadCategory.$zero,
    destinationPath: "",
  };
}

const CATEGORY_OPTIONS_WITH_AUTO = [
  { value: DownloadCategory.$zero, label: "Auto-detect" },
  ...CATEGORY_OPTIONS,
];

function AddUrlDialog({ open, onClose, onAdded }: AddUrlDialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const urlInputRef = useRef<HTMLInputElement>(null);
  const probeIdRef = useRef(0);

  const [step, setStep] = useState<Step>(Step.StepAddUrl);
  const [request, setRequest] = useState<AddDownload>(() => defaultRequest());
  const [totalBytes, setTotalBytes] = useState(0);
  const [probing, setProbing] = useState(false);
  const [browsing, setBrowsing] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fileNameStem, setFileNameStem] = useState("");
  const [fileExtension, setFileExtension] = useState("");

  const update = (patch: Partial<AddDownload>) =>
    setRequest((r) => ({ ...r, ...patch }));

  useEffect(() => {
    if (!open) {
      dialogRef.current?.close();
      return;
    }
    setStep(Step.StepAddUrl);
    setRequest(defaultRequest());
    setTotalBytes(0);
    setError(null);
    setProbing(false);
    setBrowsing(false);
    setSubmitting(false);
    setFileNameStem("");
    setFileExtension("");

    dialogRef.current?.showModal();
    requestAnimationFrame(() => urlInputRef.current?.focus());

    navigator.clipboard
      ?.readText()
      .then((text) => {
        if (/^https?:\/\//i.test(text.trim())) update({ url: text.trim() });
      })
      .catch(() => {});
  }, [open]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    const onCancel = (e: Event) => {
      e.preventDefault();
      onClose();
    };
    dialog.addEventListener("cancel", onCancel);
    return () => dialog.removeEventListener("cancel", onCancel);
  }, [onClose]);

  function handleBackdropClick(e: React.MouseEvent<HTMLDialogElement>) {
    const rect = e.currentTarget.getBoundingClientRect();
    const inside =
      e.clientX >= rect.left &&
      e.clientX <= rect.right &&
      e.clientY >= rect.top &&
      e.clientY <= rect.bottom;
    if (!inside) onClose();
  }

  async function handleNext() {
    const trimmed = request.url.trim();
    if (!trimmed) return;
    let parsedURL: URL;
    try {
      parsedURL = new URL(trimmed);
    } catch {
      setError("Not a valid URL");
      return;
    }
    if (
      (parsedURL.protocol !== "http:" && parsedURL.protocol !== "https:") ||
      !parsedURL.hostname
    ) {
      setError("Not a valid URL");
      return;
    }

    setError(null);
    setProbing(true);
    const id = ++probeIdRef.current;

    try {
      const meta = await DownloadService.ProbeMetadata(trimmed);
      if (id !== probeIdRef.current) return;
      update({
        url: trimmed,
        fileName: meta?.fileName ?? "",
        category: meta?.category ?? DownloadCategory.$zero,
        destinationPath: meta?.destinationPath ?? "",
      });
      const fileName = meta?.fileName ?? "";
      const dot = fileName.lastIndexOf(".");
      if (dot > 0) {
        setFileNameStem(fileName.slice(0, dot));
        setFileExtension(fileName.slice(dot));
      } else {
        setFileNameStem(fileName);
        setFileExtension("");
      }
      setTotalBytes(meta?.totalBytes ?? 0);
    } catch (e) {
      if (id !== probeIdRef.current) return;
      setError(
        e instanceof Error
          ? e.message
          : typeof e === "string"
            ? e
            : "Could not reach this URL",
      );
      update({
        url: trimmed,
        fileName: "",
        category: DownloadCategory.$zero,
        destinationPath: "",
      });
      setTotalBytes(0);
      return;
    } finally {
      if (id === probeIdRef.current) setProbing(false);
    }

    setStep(Step.StepDetails);
  }

  async function handleBrowse() {
    if (browsing) return;
    setBrowsing(true);
    try {
      const path = await DialogService.SelectDirectory();
      if (path) update({ destinationPath: path });
    } catch {
      // user cancelled or picker failed — leave field as-is
    } finally {
      setBrowsing(false);
    }
  }

  async function handleDownload() {
    if (submitting) return;
    setSubmitting(true);
    setError(null);
    try {
      await DownloadService.DownloadURL({
        ...request,
        fileName: `${fileNameStem}${fileExtension}`,
      });
      onAdded();
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSubmitting(false);
    }
  }

  function goBack() {
    setStep(Step.StepAddUrl);
    setError(null);
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key !== "Enter") return;
    e.preventDefault();
    if (step === Step.StepAddUrl) handleNext();
    else handleDownload();
  }

  if (!open) return null;

  return (
    <dialog
      ref={dialogRef}
      className="dl-dialog"
      onKeyDown={handleKeyDown}
      onClick={handleBackdropClick}
    >
      <div className="dl-dialog-content" onClick={(e) => e.stopPropagation()}>
        <div className="dl-dialog-header">
          <h2 className="dl-dialog-title">
            {step === Step.StepAddUrl ? "Add download" : "Download details"}
          </h2>
        </div>

        {step === Step.StepAddUrl ? (
          <div className="dl-dialog-body">
            <label className="dl-field">
              <span className="dl-field-label">URL</span>
              <input
                ref={urlInputRef}
                className="dl-input"
                type="url"
                placeholder="https://example.com/file.zip"
                value={request.url}
                onChange={(e) => update({ url: e.target.value })}
                disabled={probing}
              />
            </label>
            {error && <div className="dl-error">{error}</div>}
          </div>
        ) : (
          <div className="dl-dialog-body">
            <div className="dl-dialog-url" title={request.url}>
              {request.url}
            </div>

            <label className="dl-field">
              <span className="dl-field-label">File name</span>
              <div className="dl-filename-row">
                <input
                  className="dl-input"
                  type="text"
                  value={fileNameStem}
                  placeholder="(server will decide)"
                  onChange={(e) => setFileNameStem(e.target.value)}
                />
                {fileExtension && (
                  <span className="dl-filename-extension" aria-label="File extension">
                    {fileExtension}
                  </span>
                )}
              </div>
            </label>

            <label className="dl-field">
              <span className="dl-field-label">Category</span>
              <div className="dl-filter">
                <select
                  className="dl-filter-select"
                  value={request.category}
                  onChange={(e) =>
                    update({ category: e.target.value as DownloadCategory })
                  }
                >
                  {CATEGORY_OPTIONS_WITH_AUTO.map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
                <span className="dl-filter-chevron">
                  <ChevronDown size={14} />
                </span>
              </div>
            </label>

            <div className="dl-field">
              <span className="dl-field-label">Save to</span>
              <div className="dl-path-row">
                <div
                  className="dl-path"
                  title={request.destinationPath || "Default downloads folder"}
                >
                  {request.destinationPath || "Default downloads folder"}
                </div>
                <button
                  type="button"
                  className="dl-btn-icon"
                  onClick={handleBrowse}
                  disabled={browsing}
                  title="Choose folder"
                  aria-label="Choose folder"
                >
                  <FolderOpen size={14} />
                </button>
              </div>
            </div>

            {totalBytes > 0 && (
              <div className="dl-dialog-size">{formatBytes(totalBytes)}</div>
            )}

            {error && <div className="dl-error">{error}</div>}
          </div>
        )}

        <div className="dl-dialog-footer">
          {step === Step.StepAddUrl ? (
            <>
              <button
                className="dl-btn-ghost"
                onClick={onClose}
                disabled={probing}
              >
                Cancel
              </button>
              <button
                className="dl-btn-primary"
                onClick={handleNext}
                disabled={probing || !request.url.trim()}
              >
                {probing ? "Checking…" : "Next"}
              </button>
            </>
          ) : (
            <>
              <button
                className="dl-btn-ghost"
                onClick={goBack}
                disabled={submitting}
              >
                Back
              </button>
              <button
                className="dl-btn-primary"
                onClick={handleDownload}
                disabled={submitting}
              >
                {submitting ? "Starting…" : "Download"}
              </button>
            </>
          )}
        </div>
      </div>
    </dialog>
  );
}

export default AddUrlDialog;
