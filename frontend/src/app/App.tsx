import DownloadsPanel from "../feature/DownloadsPanel";
import SettingsPanel from "../feature/setting/SettingsPanel";

function App() {
  const view = new URLSearchParams(window.location.search).get("view");
  if (view === "settings") {
    return <SettingsPanel />;
  }
  return (
    <>
      <DownloadsPanel />
    </>
  );
}

export default App;
