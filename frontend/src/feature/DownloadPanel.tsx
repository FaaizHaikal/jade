import "./download.css";
import DownloadList from "./download/components/DownloadList";
import DownloadPagination from "./download/components/DownloadPagination";
import DownloadToolbar from "./download/components/DownloadToolbar";
import { useDownloads } from "./download/hooks/useDownloads";

function DownloadsPanel() {
  const {
    listQuery,
    patchListQuery,
    setFilter,
    items,
    totalPages,
    isLoading,
    error,
  } = useDownloads();

  return (
    <div className="dl-panel">
      <DownloadToolbar
        listQuery={listQuery}
        setFilter={setFilter}
        onAddUrl={() => console.log("open Add URL dialog")}
        onOpenSettings={() => console.log("open settings")}
      />

      {error && (
        <div className="dl-error">Failed to load downloads: {error.message}</div>
      )}

      <DownloadList items={items} isLoading={isLoading} />

      <DownloadPagination
        page={listQuery.Page}
        totalPages={totalPages}
        onPageChange={(p) => patchListQuery({ Page: p })}
      />
    </div>
  );
}

export default DownloadsPanel;
