"use client";

import { useActionState, useEffect } from "react";

import { Button } from "@/components/ui/button";
import type { AuthUser } from "@/features/auth/types";
import { useToast } from "@/providers/toast-provider";
import { updateProfile } from "../actions";
import type { ProfileState } from "../types";
import { Field } from "./field";

const initialState: ProfileState = {};

export function ProfileForm({ user }: { user: AuthUser }) {
  const [state, formAction, pending] = useActionState(updateProfile, initialState);
  const toast = useToast();

  useEffect(() => {
    if (state.success) toast.success("Đã lưu thông tin cá nhân.");
  }, [state, toast]);

  return (
    <form action={formAction} className="mt-5 grid gap-4 sm:grid-cols-2" noValidate>
      <Field
        label="Họ và tên"
        name="name"
        autoComplete="name"
        defaultValue={state.values?.name ?? user.name}
        error={state.errors?.name}
        className="sm:col-span-2"
      />
      <Field label="Email" name="email" type="email" value={user.email} readOnly hint="Chưa hỗ trợ đổi email." />
      <Field
        label="Số điện thoại"
        name="phone"
        type="tel"
        value={user.phone}
        readOnly
        hint="Chưa hỗ trợ đổi số điện thoại."
      />
      <Field
        label="Địa chỉ"
        name="address"
        autoComplete="street-address"
        placeholder="Số nhà, tên đường, phường/xã, tỉnh/thành phố"
        defaultValue={state.values?.address ?? user.address}
        error={state.errors?.address}
        className="sm:col-span-2"
      />

      {state.formError && (
        <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-xs text-red-700 sm:col-span-2">
          {state.formError}
        </p>
      )}

      <div className="sm:col-span-2">
        <Button type="submit" disabled={pending}>
          {pending ? "Đang lưu..." : "Lưu thay đổi"}
        </Button>
      </div>
    </form>
  );
}
