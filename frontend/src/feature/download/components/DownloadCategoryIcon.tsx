import {
  File,
  FileText,
  Music,
  Image,
  Video,
  Archive,
  Package,
  type LucideIcon,
} from "lucide-react";
import { DownloadCategory } from "../../../../bindings/jade/internal/constant";

const ICONS: Record<DownloadCategory, LucideIcon> = {
  [DownloadCategory.$zero]: File,
  [DownloadCategory.DownloadCategoryGeneral]: File,
  [DownloadCategory.DownloadCategoryDocument]: FileText,
  [DownloadCategory.DownloadCategoryAudio]: Music,
  [DownloadCategory.DownloadCategoryImage]: Image,
  [DownloadCategory.DownloadCategoryVideo]: Video,
  [DownloadCategory.DownloadCategoryArchive]: Archive,
  [DownloadCategory.DownloadCategoryProgram]: Package,
};

interface DownloadCategoryIconProps {
  category: DownloadCategory;
  size?: number;
  className?: string;
  strokeWidth?: number;
}

export function DownloadCategoryIcon({
  category,
  size = 20,
  className,
  strokeWidth = 2,
}: DownloadCategoryIconProps) {
  const Icon = ICONS[category] ?? File;
  return <Icon size={size} className={className} strokeWidth={strokeWidth} />;
}
