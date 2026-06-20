import { useAuthService } from "@/services";
import { useAuthStore } from "@/stores";

const useAuth = () => {
  const { authUser, token, CLEAR_AUTH } = useAuthStore();
  const { unauthenticatedCredentials } = useAuthService();

  const checkAuth = () => {
    return authUser && token;
  };

  const logout = async () => {
    unauthenticatedCredentials().then(() => {
      CLEAR_AUTH();
      window.location.href = "/login";
    });
  };

  return {
    userFullname: authUser?.first_name + " " + authUser?.last_name,
    userRole: authUser?.role,
    userFirstName: authUser?.first_name,
    userImage: authUser?.user_profile,
    cover_photo: authUser?.cover_photo,
    bio: authUser?.bio,
    checkAuth,
    logout,
  };
};

export { useAuth };
