import { createContext, useContext, useEffect, useState } from "react";
import type { ReactNode } from "react";

type AuthContextType = {
  isAuthenticated: boolean | null;
  checkAuthentication: () => Promise<void>;
};

const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [isAuthenticated, setIsAuthenticated] =
    useState<boolean | null>(null);

  async function checkAuthentication() {
    try {
      const response = await fetch("http://localhost:8080/user/me", {
        credentials: "include",
      });

      setIsAuthenticated(response.ok);
    } catch {
      setIsAuthenticated(false);
    }
  }

  useEffect(() => {
    void checkAuthentication();
  }, []);

  return (
    <AuthContext.Provider
      value={{ isAuthenticated, checkAuthentication }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);

  if (!context) {
    throw new Error("useAuth must be used inside AuthProvider");
  }

  return context;
}
