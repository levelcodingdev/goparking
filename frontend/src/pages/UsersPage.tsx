import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { ArrowLeft, Loader2, LogOut, Users } from 'lucide-react';
import { getUsers } from '../lib/api';
import { useAuth } from '../lib/auth';

function formatDate(value: string) {
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(value));
}

export function UsersPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const [isLoggingOut, setIsLoggingOut] = useState(false);

  const usersQuery = useQuery({
    queryKey: ['users'],
    queryFn: getUsers,
    enabled: !auth.isBootstrapping && auth.user?.role === 'admin',
  });

  async function handleLogout() {
    setIsLoggingOut(true);
    await auth.logout();
    await navigate({ to: '/login' });
  }

  return (
    <main className="min-h-screen bg-mist">
      <header className="border-b border-line bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-6 py-5">
          <div>
            <p className="text-sm font-semibold uppercase tracking-[0.16em] text-brand">
              Admin
            </p>
            <h1 className="mt-1 text-2xl font-semibold text-ink">Users</h1>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            <Link
              className="inline-flex items-center gap-2 rounded-lg border border-line bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 transition hover:border-slate-300 hover:bg-slate-50"
              to="/dashboard"
            >
              <ArrowLeft className="h-4 w-4" aria-hidden="true" />
              Dashboard
            </Link>
            <button
              className="inline-flex items-center gap-2 rounded-lg border border-line bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 transition hover:border-slate-300 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-70"
              type="button"
              onClick={handleLogout}
              disabled={isLoggingOut}
            >
              <LogOut className="h-4 w-4" aria-hidden="true" />
              {isLoggingOut ? 'Logging out...' : 'Logout'}
            </button>
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-6xl px-6 py-8">
        <section className="rounded-lg border border-line bg-white shadow-soft">
          <div className="flex flex-col gap-3 border-b border-line p-5 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 className="text-lg font-semibold text-ink">All users</h2>
              <p className="mt-1 text-sm text-slate-500">
                Admin-only view of registered users.
              </p>
            </div>

            <span className="inline-flex w-fit items-center gap-2 rounded-lg bg-teal-50 px-3 py-2 text-sm font-semibold text-brand">
              <Users className="h-4 w-4" aria-hidden="true" />
              {usersQuery.data?.length ?? 0} users
            </span>
          </div>

          {usersQuery.isLoading ? (
            <div className="flex min-h-72 items-center justify-center text-slate-500">
              <Loader2 className="mr-2 h-5 w-5 animate-spin" aria-hidden="true" />
              Loading users...
            </div>
          ) : usersQuery.isError ? (
            <div className="m-5 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">
              Users could not be loaded right now.
            </div>
          ) : usersQuery.data?.length === 0 ? (
            <div className="p-8 text-center text-sm text-slate-500">
              No users found.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="min-w-full divide-y divide-line text-left text-sm">
                <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-[0.12em] text-slate-500">
                  <tr>
                    <th className="px-5 py-3">ID</th>
                    <th className="px-5 py-3">Email</th>
                    <th className="px-5 py-3">Created</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {usersQuery.data?.map((user) => (
                    <tr className="text-slate-700" key={user.id}>
                      <td className="whitespace-nowrap px-5 py-4 font-semibold text-ink">
                        #{user.id}
                      </td>
                      <td className="px-5 py-4">{user.email}</td>
                      <td className="whitespace-nowrap px-5 py-4">
                        {formatDate(user.createdAt)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
