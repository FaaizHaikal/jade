import { useState } from "react";
import "./download.css";
import DownloadList from "./download/components/DownloadList";
import DownloadPagination from "./download/components/DownloadPagination";
import DownloadToolbar from "./download/components/DownloadToolbar";
import AddUrlDialog from "./download/components/AddUrlDialog";
import { useDownloadList } from "./download/hooks/useDownloadList";
import SettingsPanel from "./setting/SettingsPanel";

function DownloadsPanel() {
  const {
    listQuery,
    patchListQuery,
    setFilter,
    items,
    totalPages,
    isLoading,
    error,
    refresh,
  } = useDownloadList();

  const [addOpen, setAddOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  return (
    <div className="dl-panel">
      <DownloadToolbar
        listQuery={listQuery}
        setFilter={setFilter}
        onAddUrl={() => setAddOpen(true)}
        onOpenSettings={() => setSettingsOpen(true)}
      />

      {error && (
        <div className="dl-error">
          Failed to load downloads: {error.message}
        </div>
      )}

      <DownloadList
        items={items}
        isLoading={isLoading}
        onChanged={refresh}
      />

      <DownloadPagination
        page={listQuery.Page}
        totalPages={totalPages}
        onPageChange={(p) => patchListQuery({ Page: p })}
      />

      <AddUrlDialog
        open={addOpen}
        onClose={() => setAddOpen(false)}
        onAdded={() => refresh()}
      />
      <SettingsPanel open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </div>
  );
}

export default DownloadsPanel;
