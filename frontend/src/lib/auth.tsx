import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type PropsWithChildren,
} from 'react';
import {
  getAccessToken,
  login as loginRequest,
  logout as logoutRequest,
  refreshAccessToken,
  register as registerRequest,
  setAccessToken,
} from './api';
import { decodeAccessToken, isExpired, type AccessTokenPayload } from './token';

type AuthContextValue = {
  accessToken: string | null;
  user: AccessTokenPayload | null;
  isAuthenticated: boolean;
  isBootstrapping: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: PropsWithChildren) {
  const [accessToken, setTokenState] = useState<string | null>(() => getAccessToken());
  const [isBootstrapping, setIsBootstrapping] = useState(true);

  const syncToken = useCallback((token: string | null) => {
    setAccessToken(token);
    setTokenState(token);
  }, []);

  useEffect(() => {
    function handleTokenChange(event: Event) {
      setTokenState((event as CustomEvent<string | null>).detail);
    }

    window.addEventListener('access-token-change', handleTokenChange);

    return () => {
      window.removeEventListener('access-token-change', handleTokenChange);
    };
  }, []);

  useEffect(() => {
    let active = true;

    async function bootstrap() {
      const currentToken = getAccessToken();

      if (!currentToken) {
        if (active) {
          setIsBootstrapping(false);
        }

        return;
      }

      if (currentToken && !isExpired(currentToken)) {
        if (active) {
          setTokenState(currentToken);
          setIsBootstrapping(false);
        }

        return;
      }

      const refreshedToken = await refreshAccessToken();

      if (active) {
        setTokenState(refreshedToken);
        setIsBootstrapping(false);
      }
    }

    bootstrap();

    return () => {
      active = false;
    };
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({
      accessToken,
      user: accessToken ? decodeAccessToken(accessToken) : null,
      isAuthenticated: Boolean(accessToken),
      isBootstrapping,
      login: async (email: string, password: string) => {
        const data = await loginRequest(email, password);
        syncToken(data.access_token);
      },
      register: async (email: string, password: string) => {
        await registerRequest(email, password);
      },
      logout: async () => {
        await logoutRequest();
        syncToken(null);
      },
    }),
    [accessToken, isBootstrapping, syncToken],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);

  if (!context) {
    throw new Error('useAuth must be used inside AuthProvider');
  }

  return context;
}
