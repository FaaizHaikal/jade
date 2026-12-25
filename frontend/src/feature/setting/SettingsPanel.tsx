import { useEffect, useState } from "react";
import { AppSetting } from "../../../bindings/jade/internal/jade/dao";
import {
  DialogService,
  SettingService,
} from "../../../bindings/jade/internal/jade/service";
import { AfterDownloadAction } from "../../../bindings/jade/internal/constant";
import { ChevronDown } from "lucide-react";
import "./setting.css";

type Tab = "general" | "network";
type SpeedUnit = "MB/s" | "Mbps";

function fromBitsPerSecond(bits: number, unit: SpeedUnit) {
  if (!bits) return "";
  return unit === "MB/s"
    ? (bits / 8_000_000).toString()
    : (bits / 1_000_000).toString();
}

function toBitsPerSecond(value: string, unit: SpeedUnit) {
  const number = Number(value);
  if (!Number.isFinite(number) || number <= 0) return 0;
  return unit === "MB/s"
    ? Math.round(number * 8_000_000)
    : Math.round(number * 1_000_000);
}

function SettingsPanel() {
  const [tab, setTab] = useState<Tab>("general");
  const [settings, setSettings] = useState<AppSetting | null>(null);
  const [speedUnit, setSpeedUnit] = useState<SpeedUnit>("MB/s");
  const [speedValue, setSpeedValue] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    SettingService.GetSettings()
      .then((value) => {
        setSettings(value);
        setSpeedValue(fromBitsPerSecond(value.Network.speedLimitBit, "MB/s"));
      })
      .catch((e) => setError(e instanceof Error ? e.message : String(e)));
  }, []);

  function changeSpeedUnit(nextUnit: SpeedUnit) {
    if (settings) {
      setSpeedValue(
        fromBitsPerSecond(
          toBitsPerSecond(speedValue, speedUnit),
          nextUnit,
        ),
      );
    }
    setSpeedUnit(nextUnit);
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
    const speedLimitBit = toBitsPerSecond(speedValue, speedUnit);
    if (speedLimitBit < 0) {
      setError("Maximum download speed must be 0 or greater.");
      return;
    }

    setSaving(true);
    setError(null);
    try {
      await SettingService.UpdateSettings({
        ...settings,
        Network: { ...settings.Network, speedLimitBit },
      });
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSaving(false);
    }
  }

  if (!settings) {
    return (
      <div className="setting-window">
        <div className="setting-loading">{error ?? "Loading settings…"}</div>
      </div>
    );
  }

  return (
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
                <input
                  className="setting-input"
                  value={settings.General.downloadPath}
                  readOnly
                />
                <button className="setting-button" onClick={handleBrowse}>
                  Browse
                </button>
              </div>
            </label>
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
              <span>Launch J.A.D.E on startup</span>
            </label>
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
                    value={speedUnit}
                    onChange={(event) =>
                      changeSpeedUnit(event.target.value as SpeedUnit)
                    }
                  >
                    <option value="MB/s">MB/s</option>
                    <option value="Mbps">Mbps</option>
                  </select>
                  <ChevronDown className="setting-select-chevron" size={8} />
                </div>
              </div>
              <small>0 means no limit</small>
            </label>
          </section>
        )}

        {error && <div className="setting-error">{error}</div>}
        <div className="setting-actions">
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
  );
}

export default SettingsPanel;
