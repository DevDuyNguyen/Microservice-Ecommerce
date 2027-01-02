import { Avatar } from "@/components/ui/avatar";
import { LockIcon, UserIcon } from "@/components/ui/icons";
import { logout, requireUser } from "@/features/auth";
import { PasswordForm } from "./password-form";
import { ProfileForm } from "./profile-form";

const navItemClass = "flex items-center gap-2.5 rounded-md px-3 py-2 text-sm text-ink hover:bg-cream hover:text-brand";
const cardClass = "scroll-mt-4 rounded-xl border border-line bg-white p-6";

/** Must be inside <Suspense>: reads the logged-in user at request time. Redirects to /login if there is none. */
export async function AccountView() {
  const user = await requireUser({ next: "/account" });

  return (
    <div className="grid items-start gap-6 lg:grid-cols-[260px_minmax(0,1fr)]">
      <aside className="rounded-xl border border-line bg-white p-5 lg:sticky lg:top-4">
        <div className="flex items-center gap-4 lg:flex-col lg:text-center">
          <Avatar name={user.name} size="lg" />
          <div className="max-w-full min-w-0">
            <p className="truncate font-serif text-lg font-semibold text-ink">{user.name}</p>
            <p className="truncate text-xs text-muted">{user.email}</p>
          </div>
        </div>

        <nav aria-label="Tài khoản" className="mt-5 flex flex-col gap-1 border-t border-line pt-4">
          <a href="#profile" className={navItemClass}>
            <UserIcon size={16} /> Thông tin cá nhân
          </a>
          <a href="#password" className={navItemClass}>
            <LockIcon size={16} /> Đổi mật khẩu
          </a>
        </nav>

        <form action={logout} className="mt-4 border-t border-line pt-4">
          <button type="submit" className="w-full rounded-md px-3 py-2 text-left text-sm text-brand hover:bg-cream">
            Đăng xuất
          </button>
        </form>
      </aside>

      <div className="flex min-w-0 flex-col gap-6">
        <section id="profile" className={cardClass}>
          <h2 className="font-semibold text-ink">Thông tin liên hệ</h2>
          <p className="mt-1 text-xs text-muted">Dùng để giao hàng và liên lạc về đơn hàng của bạn.</p>
          <ProfileForm user={user} />
        </section>

        <section id="password" className={cardClass}>
          <h2 className="font-semibold text-ink">Đổi mật khẩu</h2>
          <p className="mt-1 text-xs text-muted">Sau khi đổi, bạn cần đăng nhập lại.</p>
          <PasswordForm />
        </section>
      </div>
    </div>
  );
}
