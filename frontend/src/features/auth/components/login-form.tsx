"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useActionState } from "react";

import { Button } from "@/components/ui/button";
import { GoogleIcon } from "@/components/ui/icons";
import { useToast } from "@/providers/toast-provider";
import { login } from "../actions";
import type { LoginState } from "../types";

const initialState: LoginState = {};

const inputClass =
  "w-full rounded-md border border-line bg-white px-3 py-2.5 text-sm text-ink outline-none transition placeholder:text-muted/70 focus:border-brand focus:ring-2 focus:ring-brand/15";

export function LoginForm() {
  const [state, formAction, pending] = useActionState(login, initialState);
  const searchParams = useSearchParams();
  const next = searchParams.get("next") ?? "/";
  const passwordChanged = searchParams.get("passwordChanged") === "1";
  const toast = useToast();

  return (
    <div className="flex flex-col gap-5">
      {passwordChanged && (
        <p role="status" className="rounded-md bg-green-50 px-3 py-2 text-xs text-green-800">
          Đã đổi mật khẩu. Vui lòng đăng nhập lại bằng mật khẩu mới.
        </p>
      )}

      <form action={formAction} className="flex flex-col gap-4">
        <input type="hidden" name="next" value={next} />

        <label className="flex flex-col gap-1.5">
          <span className="text-xs font-semibold text-ink">Email hoặc số điện thoại</span>
          <input
            name="email"
            type="text"
            inputMode="email"
            autoComplete="username"
            placeholder="minhanh@email.com"
            required
            defaultValue={state.email}
            className={inputClass}
          />
        </label>

        <label className="flex flex-col gap-1.5">
          <span className="text-xs font-semibold text-ink">Mật khẩu</span>
          <input
            name="password"
            type="password"
            autoComplete="current-password"
            placeholder="Nhập mật khẩu"
            required
            className={inputClass}
          />
        </label>

        <div className="flex items-center justify-between text-xs">
          <label className="flex items-center gap-2 text-ink">
            <input type="checkbox" name="remember" defaultChecked className="size-3.5 accent-brand" />
            Nhớ mật khẩu
          </label>
          <Link href="/forgot-password" className="font-medium text-brand hover:underline">
            Quên mật khẩu?
          </Link>
        </div>

        {state.error && (
          <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-xs text-red-700">
            {state.error}
          </p>
        )}

        <Button type="submit" disabled={pending} className="mt-1 w-full">
          {pending ? "Đang đăng nhập..." : "Đăng nhập"}
        </Button>
      </form>

      <div className="flex items-center gap-3 text-xs text-muted">
        <span className="h-px flex-1 bg-line" />
        hoặc
        <span className="h-px flex-1 bg-line" />
      </div>

      <Button
        type="button"
        variant="secondary"
        className="w-full"
        onClick={() => toast.info("Đăng nhập bằng Google sẽ có khi backend hỗ trợ.")}
      >
        <GoogleIcon />
        Tiếp tục với Google
      </Button>

      <p className="text-center text-xs text-muted">
        Chưa có tài khoản?{" "}
        <Link href="/register" className="font-semibold text-brand underline underline-offset-2">
          Đăng ký
        </Link>
      </p>
    </div>
  );
}
