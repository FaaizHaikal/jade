import { useCallback, useEffect, useRef, useState } from "react";
import { ListQuery } from "../../../../bindings/jade/internal/jade/dto/request";
import { SortBy } from "../../../../bindings/jade/internal/constant";
import { DownloadService } from "../../../../bindings/jade/internal/jade/service";
import {
  Download,
  Page,
} from "../../../../bindings/jade/internal/jade/dto/response";

function defaultQuery(): ListQuery {
  return {
    Filter: {},
    SortBy: SortBy.SortByLatest,
    Size: 20,
    Page: 1,
  };
}

export function useDownloadList() {
  const [listQuery, setListQuery] = useState<ListQuery>(() => defaultQuery());
  const [listResponse, setListResponse] = useState<Page<Download>>();
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);
  const requestIdRef = useRef(0);

  const patchListQuery = useCallback((partial: Partial<ListQuery>) => {
    setListQuery((q) => ({ ...q, ...partial, Page: partial.Page ?? 1 }));
  }, []);

  const setFilter = useCallback((key: string, value: string | undefined) => {
    setListQuery((q) => {
      const Filter = { ...q.Filter };
      if (value === undefined || value === "" || value === "all") {
        delete Filter[key];
      } else {
        Filter[key] = value;
      }
      return { ...q, Filter, Page: 1 };
    });
  }, []);

  const refresh = useCallback(async () => {
    const id = ++requestIdRef.current;
    setIsLoading(true);
    setError(null);
    try {
      const res = await DownloadService.GetDownloadList(listQuery);
      if (id !== requestIdRef.current) return;
      setListResponse({
        ...res,
        items: (res.items ?? []).filter((d): d is Download => d !== null),
      });
    } catch (e) {
      if (id !== requestIdRef.current) return;
      setError(e instanceof Error ? e : new Error(String(e)));
    } finally {
      if (id === requestIdRef.current) setIsLoading(false);
    }
  }, [listQuery]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  const items = listResponse?.items ?? [];
  const totalItems = listResponse?.totalItems ?? 0;
  const totalPages = listResponse?.totalPages ?? 0;

  return {
    listQuery,
    patchListQuery,
    setFilter,
    listResponse,
    items,
    totalItems,
    totalPages,
    isLoading,
    error,
    refresh,
  };
}
