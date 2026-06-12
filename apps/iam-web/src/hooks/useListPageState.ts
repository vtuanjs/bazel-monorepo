import { useCallback, useState } from "react";

export function useListPageState(defaultPageSize = 10) {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(defaultPageSize);

  const onPaginationChange = useCallback((nextPage: number, nextSize: number) => {
    setPage(nextPage);
    setPageSize(nextSize);
  }, []);

  const resetPage = useCallback(() => setPage(1), []);

  return { page, setPage, pageSize, setPageSize, onPaginationChange, resetPage };
}
