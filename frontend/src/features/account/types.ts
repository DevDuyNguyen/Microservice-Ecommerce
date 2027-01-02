/** State returned by updateProfile to the form (useActionState). */
export type ProfileState = {
  success?: boolean;
  formError?: string;
  errors?: { name?: string; address?: string };
  values?: { name: string; address: string };
};

/** State returned by changePassword. Never echoes the passwords back. */
export type PasswordState = {
  formError?: string;
  errors?: { oldPassword?: string; newPassword?: string; confirmPassword?: string };
};
