import type { PropsWithChildren } from 'react';
import { CarFront } from 'lucide-react';

export function AuthLayout({ children }: PropsWithChildren) {
  return (
    <main className="min-h-screen bg-mist">
      <div className="mx-auto grid min-h-screen w-full max-w-6xl grid-cols-1 lg:grid-cols-[1fr_440px]">
        <section className="flex flex-col justify-between px-6 py-8 sm:px-10">
          <div className="inline-flex items-center gap-3 text-lg font-semibold text-ink">
            <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-brand text-white">
              <CarFront size={22} aria-hidden="true" />
            </span>
            Parking
          </div>

          <div className="max-w-xl py-12">
            <p className="mb-4 text-sm font-semibold uppercase tracking-[0.18em] text-brand">
              Residential parking
            </p>
            <h1 className="text-4xl font-semibold leading-tight text-ink sm:text-5xl">
              Manage shared parking spaces with confidence.
            </h1>
            <p className="mt-5 max-w-lg text-base leading-7 text-slate-600">
              Reserve, confirm, and release parking spots across multiple flats
              with a clear real-time view of availability for every resident.
            </p>
          </div>

          <p className="text-sm text-slate-500">
            Secure access for residents and administrators.
          </p>
        </section>

        <section className="flex items-center px-6 pb-8 sm:px-10 lg:py-8">
          <div className="w-full rounded-lg border border-line bg-white p-6 shadow-soft sm:p-8">
            {children}
          </div>
        </section>
      </div>
    </main>
  );
}
