export type AuthResponse = {
  access_token: string;
};

export type ParkingSpot = {
  id: number;
  spotNumber: string;
  isActive: boolean;
  createdAt: string;
  status: 'available' | 'reserved' | 'occupied' | 'disabled';
  reservationId?: number;
  reservedByMe: boolean;
  reservationExpiresAt?: string;
  sessionId?: number;
  occupiedByMe: boolean;
  startedAt?: string;
  canReserve: boolean;
};

export type CreateReservationResponse = {
  id: number;
  expiresAt: string;
};

export type UserSummary = {
  id: number;
  email: string;
  createdAt: string;
};

const API_BASE_URL = import.meta.env.VITE_API_URL ?? '';

let accessToken: string | null = localStorage.getItem('access_token');
let refreshPromise: Promise<string | null> | null = null;

export function getAccessToken() {
  return accessToken;
}

export function setAccessToken(token: string | null) {
  accessToken = token;

  if (token) {
    localStorage.setItem('access_token', token);
  } else {
    localStorage.removeItem('access_token');
  }

  window.dispatchEvent(
    new CustomEvent('access-token-change', {
      detail: token,
    }),
  );
}

async function parseError(response: Response) {
  const message = await response.text();
  return message.trim() || `Request failed with status ${response.status}`;
}

export async function apiFetch<T>(
  path: string,
  options: RequestInit = {},
  retry = true,
): Promise<T> {
  const headers = new Headers(options.headers);

  if (!(options.body instanceof FormData)) {
    headers.set('Content-Type', 'application/json');
  }

  if (accessToken) {
    headers.set('Authorization', `Bearer ${accessToken}`);
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
    credentials: 'include',
  });

  if (response.status === 401 && retry && path !== '/auth/refresh') {
    const refreshed = await refreshAccessToken();

    if (refreshed) {
      return apiFetch<T>(path, options, false);
    }
  }

  if (!response.ok) {
    throw new Error(await parseError(response));
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const text = await response.text();

  if (!text) {
    return undefined as T;
  }

  return JSON.parse(text) as T;
}

export async function register(email: string, password: string) {
  await apiFetch<void>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export async function login(email: string, password: string) {
  const data = await apiFetch<AuthResponse>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });

  setAccessToken(data.access_token);
  return data;
}

export async function refreshAccessToken() {
  if (refreshPromise) {
    return refreshPromise;
  }

  refreshPromise = refreshAccessTokenRequest();

  try {
    return await refreshPromise;
  } finally {
    refreshPromise = null;
  }
}

async function refreshAccessTokenRequest() {
  try {
    const data = await apiFetch<AuthResponse>(
      '/auth/refresh',
      {
        method: 'POST',
      },
      false,
    );

    setAccessToken(data.access_token);
    return data.access_token;
  } catch {
    setAccessToken(null);
    return null;
  }
}

export async function logout() {
  try {
    await apiFetch<void>('/auth/logout', {
      method: 'POST',
    });
  } finally {
    setAccessToken(null);
  }
}

export async function getParkingSpots() {
  return apiFetch<ParkingSpot[]>('/parking-spots/');
}

export async function createReservation(spotId: number) {
  return apiFetch<CreateReservationResponse>('/reservations/create', {
    method: 'POST',
    body: JSON.stringify({ spotId }),
  });
}

export async function confirmReservation(reservationId: number) {
  return apiFetch<void>(`/reservations/${reservationId}/confirm`, {
    method: 'POST',
  });
}

export async function cancelReservation(reservationId: number) {
  return apiFetch<void>(`/reservations/${reservationId}/cancel`, {
    method: 'POST',
  });
}

export async function endParkingSession() {
  return apiFetch<void>('/parking/end', {
    method: 'POST',
  });
}

export async function getUsers() {
  return apiFetch<UserSummary[]>('/users/');
}
