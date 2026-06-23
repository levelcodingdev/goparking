export type AccessTokenPayload = {
  user_id?: number;
  role?: string;
  exp?: number;
};

export function decodeAccessToken(token: string): AccessTokenPayload | null {
  const [, payload] = token.split('.');

  if (!payload) {
    return null;
  }

  try {
    const normalized = payload.replace(/-/g, '+').replace(/_/g, '/');
    const json = atob(normalized.padEnd(Math.ceil(normalized.length / 4) * 4, '='));

    return JSON.parse(json) as AccessTokenPayload;
  } catch {
    return null;
  }
}

export function isExpired(token: string) {
  const payload = decodeAccessToken(token);

  if (!payload?.exp) {
    return false;
  }

  return payload.exp * 1000 <= Date.now();
}
