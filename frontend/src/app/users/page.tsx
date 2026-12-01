import type { Metadata } from "next";
import { connection } from "next/server";

import { getUsers, UserList } from "@/features/users";

export const metadata: Metadata = {
  title: "Người dùng",
};

export default async function UsersPage() {
  await connection(); // fetch at request time, not at build time
  const { items } = await getUsers();

  return (
    <section className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">Người dùng</h1>
      <UserList users={items} />
    </section>
  );
}
