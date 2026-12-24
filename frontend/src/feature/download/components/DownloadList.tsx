import { Download } from "../../../../bindings/jade/internal/jade/dto/response";
import DownloadItem from "./DownloadItem";

type DownloadListProps = {
  items: Download[];
  isLoading: boolean;
};

function DownloadList({ items, isLoading }: DownloadListProps) {
  if (isLoading) return <div className="dl-loading">Loading…</div>;
  if (!items.length) return <div className="dl-empty">No downloads yet.</div>;

  return (
    <div className="dl-list">
      {items.map((item) => {
        return <DownloadItem key={item.id} item={item} />;
      })}
    </div>
  );
}

export default DownloadList;
