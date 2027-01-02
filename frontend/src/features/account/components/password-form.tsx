"use client";

import { useActionState } from "react";

import { Button } from "@/components/ui/button";
import { changePassword } from "../actions";
import type { PasswordState } from "../types";
import { Field } from "./field";

const initialState: PasswordState = {};

export function PasswordForm() {
  const [state, formAction, pending] = useActionState(changePassword, initialState);

  return (
    <form action={formAction} className="mt-5 grid gap-4 sm:grid-cols-2" noValidate>
      <Field
        label="Mật khẩu hiện tại"
        name="oldPassword"
        type="password"
        autoComplete="current-password"
        error={state.errors?.oldPassword}
        className="sm:col-span-2"
      />
      <Field
        label="Mật khẩu mới"
        name="newPassword"
        type="password"
        autoComplete="new-password"
        hint="Ít nhất 8 ký tự."
        error={state.errors?.newPassword}
      />
      <Field
        label="Nhập lại mật khẩu mới"
        name="confirmPassword"
        type="password"
        autoComplete="new-password"
        error={state.errors?.confirmPassword}
      />

      {state.formError && (
        <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-xs text-red-700 sm:col-span-2">
          {state.formError}
        </p>
      )}

      <div className="sm:col-span-2">
        <Button type="submit" disabled={pending}>
          {pending ? "Đang đổi..." : "Đổi mật khẩu"}
        </Button>
      </div>
    </form>
  );
}
