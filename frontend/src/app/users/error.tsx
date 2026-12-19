"use client";

import { useEffect } from "react";

import { Button } from "@/components/ui/button";

export default function UsersError({ error, retry }: { error: unknown; retry: () => void }) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <div className="flex flex-col items-start gap-3">
      <h2 className="text-lg font-semibold">Không tải được danh sách người dùng</h2>
      <p className="text-sm text-zinc-500">Kiểm tra user-service và API Gateway đã chạy chưa.</p>
      <Button variant="secondary" onClick={() => retry()}>
        Thử lại
      </Button>
    </div>
  );
}
