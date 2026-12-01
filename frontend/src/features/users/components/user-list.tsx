import type { User } from "../types";

export function UserList({ users }: { users: User[] }) {
  if (users.length === 0) {
    return <p className="text-zinc-500">Chưa có người dùng nào.</p>;
  }

  return (
    <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
      {users.map((user) => (
        <li key={user.id} className="px-4 py-3">
          <p className="font-medium">{user.name}</p>
          <p className="text-sm text-zinc-500">{user.email}</p>
        </li>
      ))}
    </ul>
  );
}
