import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import {
  Car,
  CheckCircle2,
  Info,
  Loader2,
  LogOut,
  Users,
  XCircle,
} from 'lucide-react';
import {
  cancelReservation,
  confirmReservation,
  createReservation,
  endParkingSession,
  getParkingSpots,
  type CreateReservationResponse,
  type ParkingSpot,
} from '../lib/api';
import { useAuth } from '../lib/auth';

function formatDate(value: string) {
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(value));
}

function getRemainingMs(value?: string, now = Date.now()) {
  if (!value) {
    return null;
  }

  return Math.max(new Date(value).getTime() - now, 0);
}

function formatRemainingTime(remainingMs: number | null) {
  if (remainingMs === null) {
    return null;
  }

  const totalSeconds = Math.ceil(remainingMs / 1000);
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;

  if (hours > 0) {
    return `${hours}:${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
  }

  return `${minutes}:${String(seconds).padStart(2, '0')}`;
}

function hasTimeLeft(remainingMs: number | null) {
  return remainingMs !== null && remainingMs > 0;
}

function getStatusLabel(spot: ParkingSpot) {
  if (spot.reservedByMe) {
    return 'Reserved by you';
  }

  if (spot.occupiedByMe) {
    return 'Occupied by you';
  }

  switch (spot.status) {
    case 'available':
      return 'Available';
    case 'reserved':
      return 'Reserved';
    case 'occupied':
      return 'Occupied';
    case 'disabled':
      return 'Disabled';
    default:
      return 'Unavailable';
  }
}

export function DashboardPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [isLoggingOut, setIsLoggingOut] = useState(false);
  const [selectedSpot, setSelectedSpot] = useState<ParkingSpot | null>(null);
  const [pendingReservation, setPendingReservation] = useState<
    (CreateReservationResponse & { spotId: number }) | null
  >(null);
  const [spotView, setSpotView] = useState<'all' | 'available'>('all');
  const [now, setNow] = useState(() => Date.now());

  const spotsQuery = useQuery({
    queryKey: ['parking-spots'],
    queryFn: getParkingSpots,
    refetchInterval: 5000,
    refetchIntervalInBackground: false,
  });
  const refetchParkingSpots = spotsQuery.refetch;

  const createReservationMutation = useMutation({
    mutationFn: createReservation,
    onSuccess: async (reservation, spotId) => {
      setPendingReservation({ ...reservation, spotId });
      await queryClient.invalidateQueries({ queryKey: ['parking-spots'] });
    },
  });

  const confirmReservationMutation = useMutation({
    mutationFn: confirmReservation,
    onSuccess: async () => {
      const spotId = selectedSpot?.id;
      setPendingReservation(null);
      const result = await refetchParkingSpots();
      const refreshedSpot = result.data?.find((spot) => spot.id === spotId);

      if (refreshedSpot) {
        setSelectedSpot(refreshedSpot);
      }
    },
  });

  const cancelReservationMutation = useMutation({
    mutationFn: cancelReservation,
    onSuccess: async () => {
      setPendingReservation(null);
      setSelectedSpot(null);
      await refetchParkingSpots();
    },
  });

  const endParkingSessionMutation = useMutation({
    mutationFn: endParkingSession,
    onSuccess: async () => {
      setSelectedSpot(null);
      await refetchParkingSpots();
    },
  });

  useEffect(() => {
    const timerID = window.setInterval(() => {
      setNow(Date.now());
    }, 1000);

    return () => window.clearInterval(timerID);
  }, []);

  const spots = spotsQuery.data ?? [];
  const visibleSpots = spotView === 'available'
    ? spots.filter((spot) => {
      return spot.canReserve && pendingReservation?.spotId !== spot.id;
    })
    : spots;
  const hasActiveParkingSession = spots.some((spot) => spot.occupiedByMe);
  const availableCount = spots.filter((spot) => {
    return (
      spot.canReserve &&
      !hasActiveParkingSession &&
      pendingReservation?.spotId !== spot.id
    );
  }).length;

  const isReservationPending = selectedSpot
    ? pendingReservation?.spotId === selectedSpot.id
    : false;

  const isSelectedReserved = selectedSpot
    ? selectedSpot.reservedByMe
    : false;
  const selectedReservationID = isReservationPending
    ? pendingReservation?.id
    : selectedSpot?.reservationId;
  const canActOnSelectedReservation = Boolean(selectedReservationID) && (
    isReservationPending ||
    Boolean(selectedSpot?.reservedByMe)
  );

  const selectedReservationExpiresAt = isReservationPending
    ? pendingReservation?.expiresAt
    : selectedSpot?.reservationExpiresAt;
  const selectedReservationRemainingMs = getRemainingMs(
    selectedReservationExpiresAt,
    now,
  );
  const selectedReservationTimeLeft = formatRemainingTime(
    selectedReservationRemainingMs,
  );

  useEffect(() => {
    if (!selectedSpot) {
      return;
    }

    const refreshedSpot = spots.find((spot) => spot.id === selectedSpot.id);

    if (refreshedSpot) {
      setSelectedSpot(refreshedSpot);
    }
  }, [selectedSpot?.id, spots]);

  useEffect(() => {
    if (!selectedSpot || spotView === 'all') {
      return;
    }

    const isSelectedSpotVisible = spots.some((spot) => {
      return (
        spot.id === selectedSpot.id &&
        spot.canReserve &&
        pendingReservation?.spotId !== spot.id
      );
    });

    if (!isSelectedSpotVisible) {
      setSelectedSpot(null);
    }
  }, [pendingReservation?.spotId, selectedSpot, spotView, spots]);

  useEffect(() => {
    if (!pendingReservation || getRemainingMs(pendingReservation.expiresAt, now) !== 0) {
      return;
    }

    setPendingReservation(null);
    setSelectedSpot(null);
    void refetchParkingSpots();
  }, [now, pendingReservation, refetchParkingSpots]);

  useEffect(() => {
    const hasExpiredReservation = spots.some((spot) => {
      return getRemainingMs(spot.reservationExpiresAt, now) === 0;
    });

    if (hasExpiredReservation) {
      if (getRemainingMs(selectedSpot?.reservationExpiresAt, now) === 0) {
        setSelectedSpot(null);
      }

      void refetchParkingSpots();
    }
  }, [now, spots, selectedSpot, refetchParkingSpots]);

  function handleSpotSelect(spot: ParkingSpot) {
    if (!spot.isActive || spot.status === 'disabled') {
      return;
    }

    createReservationMutation.reset();
    confirmReservationMutation.reset();
    cancelReservationMutation.reset();
    endParkingSessionMutation.reset();
    setSelectedSpot(spot);
  }

  async function handleReserveSpot() {
    if (!selectedSpot || !selectedSpot.canReserve || hasActiveParkingSession) {
      return;
    }

    await createReservationMutation.mutateAsync(selectedSpot.id);
  }

  async function handleConfirmReservation() {
    if (!selectedReservationID || !canActOnSelectedReservation) {
      return;
    }

    await confirmReservationMutation.mutateAsync(selectedReservationID);
  }

  async function handleCancelReservation() {
    if (!selectedReservationID || !canActOnSelectedReservation) {
      return;
    }

    await cancelReservationMutation.mutateAsync(selectedReservationID);
  }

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
              Parking dashboard
            </p>
            <h1 className="mt-1 text-2xl font-semibold text-ink">Overview</h1>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            {auth.user?.role === 'admin' ? (
              <Link
                className="inline-flex items-center gap-2 rounded-lg border border-line bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 transition hover:border-slate-300 hover:bg-slate-50"
                to="/admin/users"
              >
                <Users className="h-4 w-4" aria-hidden="true" />
                Users
              </Link>
            ) : null}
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
        <section className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
          <div className="rounded-lg border border-line bg-white p-5 shadow-soft">
            <div className="flex flex-col gap-3 border-b border-line pb-4 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <h2 className="text-lg font-semibold text-ink">Parking spots</h2>
                <p className="mt-1 text-sm text-slate-500">
                  Choose a spot from the hall to start a reservation.
                </p>
              </div>

              <div className="flex flex-col gap-3 sm:items-end">
                <div className="inline-flex rounded-lg border border-line bg-slate-100 p-1">
                  <button
                    className={[
                      'rounded-md px-4 py-1.5 text-sm font-semibold transition',
                      spotView === 'all'
                        ? 'bg-white text-ink shadow-sm'
                        : 'text-slate-500 hover:text-ink',
                    ].join(' ')}
                    type="button"
                    onClick={() => setSpotView('all')}
                  >
                    All
                  </button>
                  <button
                    className={[
                      'rounded-md px-4 py-1.5 text-sm font-semibold transition',
                      spotView === 'available'
                        ? 'bg-brand text-white shadow-sm'
                        : 'text-slate-500 hover:text-ink',
                    ].join(' ')}
                    type="button"
                    onClick={() => setSpotView('available')}
                  >
                    Available
                  </button>
                </div>

                <div className="flex flex-wrap gap-3 text-xs font-semibold text-slate-600">
                  <span className="inline-flex items-center gap-2">
                    <span className="h-3 w-3 rounded-sm bg-teal-500" />
                    Available
                  </span>
                  <span className="inline-flex items-center gap-2">
                    <span className="h-3 w-3 rounded-sm bg-amber-400" />
                    Reserved
                  </span>
                  <span className="inline-flex items-center gap-2">
                    <span className="h-3 w-3 rounded-sm bg-rose-400" />
                    Occupied
                  </span>
                  <span className="inline-flex items-center gap-2">
                    <span className="h-3 w-3 rounded-sm bg-slate-300" />
                    Disabled
                  </span>
                </div>
              </div>
            </div>

            <div className="mt-5 rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-center text-sm font-semibold uppercase tracking-[0.16em] text-slate-500">
              Entrance
            </div>

            {spotsQuery.isLoading ? (
              <div className="flex min-h-80 items-center justify-center text-slate-500">
                <Loader2 className="mr-2 h-5 w-5 animate-spin" aria-hidden="true" />
                Loading parking spots...
              </div>
            ) : spotsQuery.isError ? (
              <div className="mt-5 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">
                Parking spots could not be loaded right now.
              </div>
            ) : spots.length === 0 ? (
              <div className="mt-5 rounded-lg border border-dashed border-slate-300 p-8 text-center text-sm text-slate-500">
                No parking spots are available yet.
              </div>
            ) : visibleSpots.length === 0 ? (
              <div className="mt-5 rounded-lg border border-dashed border-slate-300 p-8 text-center text-sm text-slate-500">
                No available parking spots right now.
              </div>
            ) : (
              <div className="mt-5 grid grid-cols-3 gap-2 sm:grid-cols-4 md:grid-cols-6 xl:grid-cols-8">
                {visibleSpots.map((spot) => {
                  const isSelected = selectedSpot?.id === spot.id;
                  const isPending = pendingReservation?.spotId === spot.id;
                  const isReserved = spot.status === 'reserved';
                  const isOccupied = spot.status === 'occupied';
                  const isAvailable = spot.canReserve && !isPending;
                  const isDisabled = !spot.isActive || spot.status === 'disabled';
                  const reservationExpiresAt = isPending
                    ? pendingReservation?.expiresAt
                    : spot.reservationExpiresAt;
                  const reservationRemainingMs = getRemainingMs(
                    reservationExpiresAt,
                    now,
                  );
                  const reservationTimeLeft = formatRemainingTime(
                    reservationRemainingMs,
                  );

                  return (
                    <button
                      className={[
                        'min-h-16 rounded-md border p-2 text-left transition focus:outline-none focus:ring-2 focus:ring-brand focus:ring-offset-2',
                        isDisabled
                          ? 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400'
                          : spot.occupiedByMe
                            ? 'border-red-700 bg-red-700 text-white shadow-sm hover:border-red-800 hover:bg-red-800'
                            : spot.reservedByMe || isPending
                              ? 'border-orange-600 bg-orange-500 text-white shadow-sm hover:border-orange-700 hover:bg-orange-600'
                            : isSelected
                              ? 'border-amber-400 bg-amber-50 text-amber-950'
                            : isAvailable
                              ? 'border-teal-200 bg-white text-ink hover:border-brand hover:bg-teal-50'
                              : isOccupied
                                ? 'border-rose-200 bg-rose-50 text-rose-950 hover:border-rose-300'
                                : isReserved
                                  ? 'border-amber-200 bg-amber-50 text-amber-950 hover:border-amber-300'
                                  : 'border-slate-200 bg-slate-50 text-slate-500 hover:border-slate-300',
                      ].join(' ')}
                      key={spot.id}
                      type="button"
                      onClick={() => handleSpotSelect(spot)}
                      disabled={isDisabled}
                      aria-pressed={isSelected}
                    >
                      <span className="flex items-center justify-between gap-2">
                        <span className="text-xs font-semibold">
                          {spot.spotNumber}
                        </span>
                        <Car className="h-3.5 w-3.5" aria-hidden="true" />
                      </span>
                      <span className="mt-3 block text-[10px] font-semibold uppercase tracking-[0.1em]">
                        {isPending
                          ? 'Pending'
                          : getStatusLabel(spot)}
                      </span>
                      {hasTimeLeft(reservationRemainingMs) ? (
                        <span
                          className={[
                            'mt-1 block text-[10px] font-semibold',
                            spot.reservedByMe || isPending
                              ? 'text-orange-50'
                              : 'text-amber-700',
                          ].join(' ')}
                        >
                          {reservationTimeLeft}
                        </span>
                      ) : null}
                    </button>
                  );
                })}
              </div>
            )}
          </div>

          <aside className="rounded-lg border border-line bg-white p-5 shadow-soft">
            {!selectedSpot ? (
              <div>
                <span className="flex h-11 w-11 items-center justify-center rounded-lg bg-teal-50 text-brand">
                  <Info className="h-5 w-5" aria-hidden="true" />
                </span>
                <h2 className="mt-4 text-lg font-semibold text-ink">
                  Parking spot information
                </h2>
                <p className="mt-2 text-sm leading-6 text-slate-600">
                  Select an active parking spot from the hall to see its current
                  status. Only available spots can be reserved.
                </p>
                <dl className="mt-5 space-y-3 text-sm">
                  <div className="flex items-center justify-between gap-4">
                    <dt className="text-slate-500">Total spots</dt>
                    <dd className="font-semibold text-ink">{spots.length}</dd>
                  </div>
                  <div className="flex items-center justify-between gap-4">
                    <dt className="text-slate-500">Available now</dt>
                    <dd className="font-semibold text-ink">{availableCount}</dd>
                  </div>
                </dl>
              </div>
            ) : (
              <div>
                <span className="flex h-11 w-11 items-center justify-center rounded-lg bg-amber-50 text-amber-700">
                  <Car className="h-5 w-5" aria-hidden="true" />
                </span>
                <p className="mt-4 text-sm font-semibold uppercase tracking-[0.14em] text-brand">
                  Parking spot
                </p>
                <h2 className="mt-1 text-2xl font-semibold text-ink">
                  Spot {selectedSpot.spotNumber}
                </h2>

                <dl className="mt-5 space-y-3 text-sm">
                  <div className="flex items-center justify-between gap-4">
                    <dt className="text-slate-500">Status</dt>
                    <dd className="font-semibold text-ink">
                      {isReservationPending
                        ? 'Reservation pending'
                        : selectedSpot.occupiedByMe
                        ? 'Confirmed'
                        : isSelectedReserved
                        ? 'Reserved by you'
                        : getStatusLabel(selectedSpot)}
                    </dd>
                  </div>
                  <div className="flex items-center justify-between gap-4">
                    <dt className="text-slate-500">Spot number</dt>
                    <dd className="font-semibold text-ink">{selectedSpot.spotNumber}</dd>
                  </div>
                  {selectedReservationExpiresAt ? (
                    <div className="flex items-center justify-between gap-4">
                      <dt className="text-slate-500">Reserved until</dt>
                      <dd className="text-right font-semibold text-ink">
                        {formatDate(selectedReservationExpiresAt)}
                      </dd>
                    </div>
                  ) : null}
                  {hasTimeLeft(selectedReservationRemainingMs) ? (
                    <div className="flex items-center justify-between gap-4 rounded-lg bg-amber-50 px-3 py-2">
                      <dt className="font-semibold text-amber-800">Time left</dt>
                      <dd className="font-mono text-lg font-semibold text-amber-800">
                        {selectedReservationTimeLeft}
                      </dd>
                    </div>
                  ) : null}
                  {selectedSpot.startedAt ? (
                    <div className="flex items-center justify-between gap-4">
                      <dt className="text-slate-500">Started</dt>
                      <dd className="text-right font-semibold text-ink">
                        {formatDate(selectedSpot.startedAt)}
                      </dd>
                    </div>
                  ) : null}
                </dl>

                {canActOnSelectedReservation ? (
                  <div>
                    {confirmReservationMutation.isError || cancelReservationMutation.isError ? (
                      <div className="mb-3 rounded-lg border border-red-200 bg-red-50 p-3 text-sm font-semibold text-red-700">
                        {confirmReservationMutation.error instanceof Error
                          ? confirmReservationMutation.error.message
                          : cancelReservationMutation.error instanceof Error
                            ? cancelReservationMutation.error.message
                            : 'Reservation action failed.'}
                      </div>
                    ) : null}
                    <div className="mt-6 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm font-semibold text-amber-800">
                      This reservation is active. Confirm it or cancel to release the spot.
                    </div>
                    <div className="mt-4 grid grid-cols-2 gap-3">
                      <button
                        className="inline-flex items-center justify-center gap-2 rounded-lg bg-brand px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-dark disabled:cursor-not-allowed disabled:opacity-70"
                        type="button"
                        onClick={handleConfirmReservation}
                        disabled={
                          confirmReservationMutation.isPending ||
                          cancelReservationMutation.isPending
                        }
                      >
                        {confirmReservationMutation.isPending ? (
                          <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                        ) : (
                          <CheckCircle2 className="h-4 w-4" aria-hidden="true" />
                        )}
                        {confirmReservationMutation.isPending ? 'Confirming...' : 'Confirm'}
                      </button>
                      <button
                        className="inline-flex items-center justify-center gap-2 rounded-lg border border-line bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 transition hover:border-slate-300 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-70"
                        type="button"
                        onClick={handleCancelReservation}
                        disabled={
                          confirmReservationMutation.isPending ||
                          cancelReservationMutation.isPending
                        }
                      >
                        {cancelReservationMutation.isPending ? (
                          <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                        ) : (
                          <XCircle className="h-4 w-4" aria-hidden="true" />
                        )}
                        {cancelReservationMutation.isPending ? 'Cancelling...' : 'Cancel'}
                      </button>
                    </div>
                  </div>
                ) : isSelectedReserved ? (
                  <div className="mt-6 rounded-lg border border-teal-200 bg-teal-50 p-4 text-sm font-semibold text-brand">
                    <CheckCircle2 className="mr-2 inline h-4 w-4" aria-hidden="true" />
                    This spot is reserved for you.
                  </div>
                ) : selectedSpot.occupiedByMe ? (
                  <div>
                    {endParkingSessionMutation.isError ? (
                      <div className="mb-3 rounded-lg border border-red-200 bg-red-50 p-3 text-sm font-semibold text-red-700">
                        {endParkingSessionMutation.error instanceof Error
                          ? endParkingSessionMutation.error.message
                          : 'Parking session could not be ended.'}
                      </div>
                    ) : null}
                    <div className="mt-6 rounded-lg border border-teal-200 bg-teal-50 p-4 text-sm font-semibold text-brand">
                      <CheckCircle2 className="mr-2 inline h-4 w-4" aria-hidden="true" />
                      Reservation confirmed. Your parking session is active.
                    </div>
                    <button
                      className="mt-4 inline-flex w-full items-center justify-center gap-2 rounded-lg bg-brand px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-dark disabled:cursor-not-allowed disabled:opacity-70"
                      type="button"
                      onClick={() => endParkingSessionMutation.mutate()}
                      disabled={endParkingSessionMutation.isPending}
                    >
                      {endParkingSessionMutation.isPending ? (
                        <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                      ) : (
                        <XCircle className="h-4 w-4" aria-hidden="true" />
                      )}
                      {endParkingSessionMutation.isPending ? 'Ending...' : 'End session'}
                    </button>
                  </div>
                ) : selectedSpot.status === 'reserved' ? (
                  <div className="mt-6 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm font-semibold text-amber-800">
                    This spot is currently reserved by another user.
                  </div>
                ) : selectedSpot.status === 'occupied' ? (
                  <div className="mt-6 rounded-lg border border-rose-200 bg-rose-50 p-4 text-sm font-semibold text-rose-700">
                    This spot is currently occupied.
                  </div>
                ) : !selectedSpot.canReserve ? (
                  <div className="mt-6 rounded-lg border border-slate-200 bg-slate-50 p-4 text-sm font-semibold text-slate-600">
                    This spot cannot be reserved right now.
                  </div>
                ) : hasActiveParkingSession ? (
                  <div className="mt-6 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm font-semibold text-amber-800">
                    You already have an active parking session. End it before reserving another spot.
                  </div>
                ) : (
                  <div className="mt-6">
                    {createReservationMutation.isError ? (
                      <div className="mb-3 rounded-lg border border-red-200 bg-red-50 p-3 text-sm font-semibold text-red-700">
                        {createReservationMutation.error instanceof Error
                          ? createReservationMutation.error.message
                          : 'Reservation could not be created.'}
                      </div>
                    ) : null}
                    <button
                      className="inline-flex w-full items-center justify-center gap-2 rounded-lg bg-brand px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-dark disabled:cursor-not-allowed disabled:opacity-70"
                      type="button"
                      onClick={handleReserveSpot}
                      disabled={createReservationMutation.isPending}
                    >
                      {createReservationMutation.isPending ? (
                        <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                      ) : (
                        <CheckCircle2 className="h-4 w-4" aria-hidden="true" />
                      )}
                      {createReservationMutation.isPending ? 'Reserving...' : 'Reserve'}
                    </button>
                  </div>
                )}
              </div>
            )}
          </aside>
        </section>
      </div>
    </main>
  );
}
