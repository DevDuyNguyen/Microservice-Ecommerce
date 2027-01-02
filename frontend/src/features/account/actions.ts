"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { requireUser } from "@/features/auth";
import { apiFetch } from "@/lib/api-client";
import { clearAuthToken } from "@/lib/session";
import { ApiError } from "@/types/api";
import type { PasswordState, ProfileState } from "./types";

const MIN_PASSWORD_LENGTH = 8;
/** bcrypt (customer-service) rejects anything longer. */
const MAX_PASSWORD_BYTES = 72;

const isBadRequest = (error: unknown) => error instanceof ApiError && error.status === 400;

/** PATCH /customer/{id}. The id comes from the session, never from the form. */
export async function updateProfile(_prev: ProfileState, formData: FormData): Promise<ProfileState> {
  const user = await requireUser({ next: "/account" });

  const values = {
    name: String(formData.get("name") ?? "").trim(),
    address: String(formData.get("address") ?? "").trim(),
  };

  // The backend skips empty fields instead of rejecting them, so check here.
  const errors: ProfileState["errors"] = {};
  if (values.name.length < 2) errors.name = "Vui lòng nhập họ và tên.";
  if (!values.address) errors.address = "Vui lòng nhập địa chỉ.";
  if (Object.keys(errors).length > 0) return { errors, values };

  try {
    await apiFetch(`/customer/${user.id}`, {
      method: "PATCH",
      body: { name: values.name, physical_address: values.address },
      auth: true,
    });
  } catch (error) {
    // The address (checked with Mapbox) is the only field the backend validates.
    if (isBadRequest(error)) {
      return { errors: { address: "Không tìm thấy địa chỉ này. Vui lòng nhập địa chỉ có thật." }, values };
    }
    return { formError: "Chưa lưu được thông tin. Vui lòng thử lại sau.", values };
  }

  refresh(); // re-render with the new data, including the name in the header
  return { success: true };
}

/** PATCH /customer/password/{id}. The gateway rejects older tokens afterwards, so the user logs in again. */
export async function changePassword(_prev: PasswordState, formData: FormData): Promise<PasswordState> {
  const user = await requireUser({ next: "/account" });

  const oldPassword = String(formData.get("oldPassword") ?? "");
  const newPassword = String(formData.get("newPassword") ?? "");
  const confirmPassword = String(formData.get("confirmPassword") ?? "");

  const errors: PasswordState["errors"] = {};
  if (!oldPassword) errors.oldPassword = "Vui lòng nhập mật khẩu hiện tại.";
  if (newPassword.length < MIN_PASSWORD_LENGTH) {
    errors.newPassword = `Mật khẩu mới cần ít nhất ${MIN_PASSWORD_LENGTH} ký tự.`;
  } else if (Buffer.byteLength(newPassword) > MAX_PASSWORD_BYTES) {
    errors.newPassword = "Mật khẩu mới quá dài.";
  } else if (/["\\]/.test(newPassword)) {
    // TODO: remove once the gateway builds the check-login body with json.Marshal;
    // until then such a password can be saved but never used to log in.
    errors.newPassword = 'Mật khẩu mới không được chứa ký tự " hoặc \\.';
  } else if (newPassword === oldPassword) {
    errors.newPassword = "Mật khẩu mới phải khác mật khẩu hiện tại.";
  }
  if (confirmPassword !== newPassword) errors.confirmPassword = "Mật khẩu nhập lại không khớp.";
  if (Object.keys(errors).length > 0) return { errors };

  try {
    await apiFetch(`/customer/password/${user.id}`, {
      method: "PATCH",
      body: { old_password: oldPassword, new_password: newPassword },
      auth: true,
    });
  } catch (error) {
    if (isBadRequest(error)) return { errors: { oldPassword: "Mật khẩu hiện tại không đúng." } };
    return { formError: "Chưa đổi được mật khẩu. Vui lòng thử lại sau." };
  }

  await clearAuthToken();
  redirect("/login?passwordChanged=1&next=/account"); // outside try/catch: redirect() works by throwing
}
