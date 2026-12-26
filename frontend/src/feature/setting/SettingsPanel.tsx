import { useEffect, useRef, useState } from "react";
import { AppSetting } from "../../../bindings/jade/internal/jade/dao";
import {
  DialogService,
  SettingService,
} from "../../../bindings/jade/internal/jade/service";
import {
  AfterDownloadAction,
  SpeedUnit,
} from "../../../bindings/jade/internal/constant";
import { ChevronDown } from "lucide-react";
import ConfirmationDialog from "../../shared/components/ConfirmationDialog";
import "./setting.css";

type Tab = "general" | "network";
function fromBitsPerSecond(bits: number, unit: SpeedUnit) {
  if (!bits) return "";
  return unit === SpeedUnit.SpeedUnitMegabytesPerSecond
    ? (bits / 8_000_000).toString()
    : (bits / 1_000_000).toString();
}

function toBitsPerSecond(value: string, unit: SpeedUnit) {
  const number = Number(value);
  if (!Number.isFinite(number) || number <= 0) return 0;
  return unit === SpeedUnit.SpeedUnitMegabytesPerSecond
    ? Math.round(number * 8_000_000)
    : Math.round(number * 1_000_000);
}

type SettingsPanelProps = {
  open: boolean;
  onClose: () => void;
};

function SettingsPanel({ open, onClose }: SettingsPanelProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [tab, setTab] = useState<Tab>("general");
  const [settings, setSettings] = useState<AppSetting | null>(null);
  const [speedLimitUnit, setSpeedLimitUnit] = useState<SpeedUnit>(
    SpeedUnit.SpeedUnitMegabytesPerSecond,
  );
  const [speedDisplayUnit, setSpeedDisplayUnit] = useState<SpeedUnit>(
    SpeedUnit.SpeedUnitMegabytesPerSecond,
  );
  const [speedValue, setSpeedValue] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);
  const [savedDraft, setSavedDraft] = useState<AppSetting | null>(null);
  const [confirmCloseOpen, setConfirmCloseOpen] = useState(false);
  const [startupSupported, setStartupSupported] = useState(false);
  const successTimerRef = useRef<number | null>(null);

  function buildDraft(): AppSetting | null {
    if (!settings) return null;
    return {
      ...settings,
      General: {
        ...settings.General,
        speedDisplayUnit,
      },
      Network: {
        ...settings.Network,
        speedLimitBit: toBitsPerSecond(speedValue, speedLimitUnit),
        speedLimitUnit,
      },
    };
  }

  function hasUnsavedChanges() {
    const draft = buildDraft();
    return draft !== null && savedDraft !== null &&
      JSON.stringify(draft) !== JSON.stringify(savedDraft);
  }

  function closeSettings() {
    if (saving) return;
    if (hasUnsavedChanges()) {
      setConfirmCloseOpen(true);
      return;
    }
    onClose();
  }

  useEffect(() => {
    if (!open) {
      dialogRef.current?.close();
      setConfirmCloseOpen(false);
      return;
    }
    dialogRef.current?.showModal();
    setError(null);
    setSuccess(false);

    Promise.all([
      SettingService.GetSettings(),
      SettingService.SupportsStartup(),
    ])
      .then(([value, supported]) => {
        setStartupSupported(supported);
        setSettings(value);
        setSpeedLimitUnit(value.Network.speedLimitUnit);
        setSpeedDisplayUnit(value.General.speedDisplayUnit);
        setSpeedValue(
          fromBitsPerSecond(
            value.Network.speedLimitBit,
            value.Network.speedLimitUnit,
          ),
        );
        setSavedDraft({
          ...value,
          General: { ...value.General },
          Network: { ...value.Network },
        });
      })
      .catch((e) => setError(e instanceof Error ? e.message : String(e)));
  }, [open]);

  useEffect(() => {
    return () => {
      if (successTimerRef.current !== null) {
        window.clearTimeout(successTimerRef.current);
      }
    };
  }, []);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    const onCancel = (event: Event) => {
      event.preventDefault();
      closeSettings();
    };
    dialog.addEventListener("cancel", onCancel);
    return () => dialog.removeEventListener("cancel", onCancel);
  }, [onClose, saving, settings, savedDraft, speedLimitUnit, speedDisplayUnit, speedValue]);

  function handleBackdropClick(event: React.MouseEvent<HTMLDialogElement>) {
    const rect = event.currentTarget.getBoundingClientRect();
    const inside =
      event.clientX >= rect.left &&
      event.clientX <= rect.right &&
      event.clientY >= rect.top &&
      event.clientY <= rect.bottom;
    if (!inside) closeSettings();
  }

  function changeSpeedLimitUnit(nextUnit: SpeedUnit) {
    if (settings) {
      setSpeedValue(
        fromBitsPerSecond(
          toBitsPerSecond(speedValue, speedLimitUnit),
          nextUnit,
        ),
      );
    }
    setSpeedLimitUnit(nextUnit);
  }

  async function handleBrowse() {
    if (!settings) return;
    try {
      const path = await DialogService.SelectDirectory();
      if (path) {
        setSettings({
          ...settings,
          General: { ...settings.General, downloadPath: path },
        });
      }
    } catch {
      // User cancelled the native folder picker.
    }
  }

  async function handleSave() {
    if (!settings || saving) return;
    if (settings.Network.maxConcurrentDownloads < 0) {
      setError("Maximum concurrent downloads must be 0 or greater.");
      return;
    }
    if (settings.Network.maxConnections < 1) {
      setError("Maximum connections must be 1 or greater.");
      return;
    }
    const speedLimitBit = toBitsPerSecond(speedValue, speedLimitUnit);
    if (speedLimitBit < 0) {
      setError("Maximum download speed must be 0 or greater.");
      return;
    }

    setSaving(true);
    setError(null);
    const nextSettings: AppSetting = {
      ...settings,
      General: {
        ...settings.General,
        speedDisplayUnit,
      },
      Network: {
        ...settings.Network,
        speedLimitBit,
        speedLimitUnit,
      },
    };
    try {
      await SettingService.UpdateSettings(nextSettings);
      setSettings(nextSettings);
      setSavedDraft(nextSettings);
      setSuccess(true);
      if (successTimerRef.current !== null) {
        window.clearTimeout(successTimerRef.current);
      }
      successTimerRef.current = window.setTimeout(() => {
        setSuccess(false);
        successTimerRef.current = null;
      }, 1500);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSaving(false);
    }
  }

  if (!open) return null;

  if (!settings) {
    return (
      <>
        <dialog
          ref={dialogRef}
          className="setting-dialog"
          onClick={handleBackdropClick}
        >
        <div className="setting-dialog-content" onClick={(event) => event.stopPropagation()}>
          <div className="setting-loading">{error ?? "Loading settings…"}</div>
        </div>
        </dialog>
        <ConfirmationDialog
          open={confirmCloseOpen}
          title="Unsaved changes"
          description="Discard your unsaved settings changes?"
          confirmLabel="Discard"
          cancelLabel="Keep editing"
          danger
          onConfirm={() => {
            setConfirmCloseOpen(false);
            onClose();
          }}
          onCancel={() => setConfirmCloseOpen(false)}
          onClose={() => setConfirmCloseOpen(false)}
        />
      </>
    );
  }

  return (
    <>
      <dialog
        ref={dialogRef}
        className="setting-dialog"
        onClick={handleBackdropClick}
      >
      <div className="setting-dialog-content" onClick={(event) => event.stopPropagation()}>
        <div className="setting-window">
      <aside className="setting-sidebar">
        <button
          className={tab === "general" ? "setting-tab setting-tab-active" : "setting-tab"}
          onClick={() => setTab("general")}
        >
          General
        </button>
        <button
          className={tab === "network" ? "setting-tab setting-tab-active" : "setting-tab"}
          onClick={() => setTab("network")}
        >
          Network
        </button>
      </aside>

      <main className="setting-main">
        {tab === "general" ? (
          <section className="setting-section">
            <h2>General</h2>
            <label className="setting-field">
              <span>Default download folder</span>
              <div className="setting-path-row">
                <div
                  className="setting-path"
                  title={settings.General.downloadPath}
                >
                  {settings.General.downloadPath}
                </div>
                <button className="setting-button" onClick={handleBrowse}>
                  Browse
                </button>
              </div>
            </label>
            {startupSupported && (
              <label className="setting-check">
                <input
                  type="checkbox"
                  checked={settings.General.launchOnStartup}
                  onChange={(event) =>
                    setSettings({
                      ...settings,
                      General: {
                        ...settings.General,
                        launchOnStartup: event.target.checked,
                      },
                    })
                  }
                />
                <span>Launch Jade on startup</span>
              </label>
            )}
            <label className="setting-field">
              <span>After download</span>
              <div className="setting-select-wrap">
                <select
                  className="setting-input setting-select"
                  value={settings.General.afterDownloadAction}
                  onChange={(event) =>
                    setSettings({
                      ...settings,
                      General: {
                        ...settings.General,
                        afterDownloadAction: Number(event.target.value) as AfterDownloadAction,
                      },
                    })
                  }
                >
                  <option value={AfterDownloadAction.AfterDownloadActionDoNothing}>
                    Do nothing
                  </option>
                  <option value={AfterDownloadAction.AfterDownloadActionShowNotification}>
                    Show notification
                  </option>
                </select>
                <ChevronDown className="setting-select-chevron" size={14} />
              </div>
            </label>
            <label className="setting-field">
              <span>Download speed display</span>
              <div className="setting-select-wrap">
                <select
                  className="setting-input setting-select"
                  value={speedDisplayUnit}
                  onChange={(event) =>
                    setSpeedDisplayUnit(event.target.value as SpeedUnit)
                  }
                >
                  <option value={SpeedUnit.SpeedUnitMegabytesPerSecond}>MB/s</option>
                  <option value={SpeedUnit.SpeedUnitMegabitsPerSecond}>Mbps</option>
                </select>
                <ChevronDown className="setting-select-chevron" size={14} />
              </div>
            </label>
          </section>
        ) : (
          <section className="setting-section">
            <h2>Network</h2>
            <label className="setting-field">
              <span>Maximum concurrent downloads</span>
              <input
                className="setting-input"
                type="number"
                min="0"
                value={settings.Network.maxConcurrentDownloads}
                onChange={(event) =>
                  setSettings({
                    ...settings,
                    Network: {
                      ...settings.Network,
                      maxConcurrentDownloads: Number(event.target.value),
                    },
                  })
                }
              />
              <small>0 means no limit</small>
            </label>
            <label className="setting-field">
              <span>Maximum connections per download</span>
              <input
                className="setting-input"
                type="number"
                min="1"
                value={settings.Network.maxConnections}
                onChange={(event) =>
                  setSettings({
                    ...settings,
                    Network: {
                      ...settings.Network,
                      maxConnections: Number(event.target.value),
                    },
                  })
                }
              />
            </label>
            <label className="setting-field">
              <span>Maximum download speed</span>
              <div className="setting-speed-row">
                <input
                  className="setting-input"
                  type="number"
                  min="0"
                  step="0.1"
                  value={speedValue}
                  placeholder="0"
                  onChange={(event) => setSpeedValue(event.target.value)}
                />
                <div className="setting-select-wrap setting-speed-unit">
                  <select
                    className="setting-input setting-select"
                    value={speedLimitUnit}
                    onChange={(event) =>
                      changeSpeedLimitUnit(event.target.value as SpeedUnit)
                    }
                  >
                    <option value={SpeedUnit.SpeedUnitMegabytesPerSecond}>MB/s</option>
                    <option value={SpeedUnit.SpeedUnitMegabitsPerSecond}>Mbps</option>
                  </select>
                  <ChevronDown className="setting-select-chevron" size={8} />
                </div>
              </div>
              <small>0 means no limit</small>
            </label>
          </section>
        )}

        {error && <div className="setting-error">{error}</div>}
        {success && <div className="setting-success" role="status">Settings saved successfully</div>}
        <div className="setting-actions">
          <button
            type="button"
            className="setting-close"
            onClick={closeSettings}
          >
            Close
          </button>
          <button
            className="setting-save"
            onClick={handleSave}
            disabled={saving}
          >
            {saving ? "Saving…" : "Save"}
          </button>
        </div>
      </main>
    </div>
      </div>
      </dialog>
      <ConfirmationDialog
        open={confirmCloseOpen}
        title="Unsaved changes"
        description="Discard your unsaved settings changes?"
        confirmLabel="Discard"
        cancelLabel="Keep editing"
        danger
        onConfirm={() => {
          setConfirmCloseOpen(false);
          onClose();
        }}
        onCancel={() => setConfirmCloseOpen(false)}
        onClose={() => setConfirmCloseOpen(false)}
      />
    </>
  );
}

export default SettingsPanel;
