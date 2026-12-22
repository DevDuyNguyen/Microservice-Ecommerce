/** Content width for the /users section (root layout no longer adds a container). */
export default function UsersLayout({ children }: LayoutProps<"/users">) {
  return <div className="mx-auto w-full max-w-6xl px-4 py-10 sm:px-6">{children}</div>;
}
