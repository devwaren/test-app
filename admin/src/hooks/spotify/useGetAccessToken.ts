import { getEnv } from "@/components";
import { useQuery } from "@tanstack/react-query";
import axios from "axios";

type TokenResponse = {
  access_token: string;
};

type UseGetAccessToken = {
  token: string | undefined;
  isLoading: boolean;
  error: Error | null;
};

export const useGetAccessToken = (): UseGetAccessToken => {
  const clientId = getEnv("VITE_SPOTIFY_CLIENT_ID");
  const clientSecret = getEnv("VITE_SPOTIFY_CLIENT_SECRET");

  const {
    data: token,
    isLoading,
    error,
  } = useQuery<string | undefined, Error>({
    queryKey: ["playground-spotify"],
    queryFn: async () => {
      const credentials = btoa(`${clientId}:${clientSecret}`);
      const res = await axios.post<TokenResponse>(
        "https://accounts.spotify.com/api/token",
        new URLSearchParams({ grant_type: "client_credentials" }),
        {
          headers: {
            "Content-Type": "application/x-www-form-urlencoded",
            Authorization: `Basic ${credentials}`,
          },
        }
      );
      return res.data.access_token;
    },
  });

  return { token, isLoading, error };
};
