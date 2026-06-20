import { useAuth, useNavigate } from "@/hooks";
import { useEffect } from "react";

type Props = {
  children: React.ReactNode;
};

export default function CheckAuth({ children }: Props) {
  const { checkAuth } = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    const isAuthenticated = checkAuth();
    const publicRoutes = [
      "/login",
      "/register",
      "/forgot-password",
      "/reset-password",
      "/verify-email",
      "/",
    ];

    if (!isAuthenticated) {
      navigate("/login");
      return;
    }

    if (isAuthenticated && publicRoutes.includes(window.location.pathname)) {
      navigate("/dashboard");
    }
  }, [checkAuth, navigate]);

  return <>{children}</>;
}
