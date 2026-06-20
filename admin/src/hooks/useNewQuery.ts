import { useSuspenseQuery } from "@tanstack/react-query";
import Cookies from "js-cookie";
import { useHttp } from "./useHttp";
import { useAuth } from "./useAuth";

type Props = {
  api: string;
  key: string;
  id?: string;
  name?: string;
  slateTime?: number;
  onWindowFocus?: boolean;
  interval?: number;
  retry?: number;
  refetchOnMount?: boolean;
};

const useNewQuery = <T,>({
  key,
  api,
  id,
  name,
  slateTime = 30000,
  onWindowFocus = true,
  interval = 35000,
  retry = 3,
  refetchOnMount = true,
}: Props) => {
  const { httpClient } = useHttp();

  const queryKey = [key, id, name].filter(Boolean);
  const { checkAuth } = useAuth();

  const result = useSuspenseQuery<T>({
    queryKey,
    queryFn: async (): Promise<T> => {
      const token = checkAuth();

      if (!token) {
        throw new Error("User is not authenticated");
      }

      const endpoint = `${api}/${id || ""}${name || ""}`;
      const magicAncestralkey = import.meta.env.VITE_MAGIC_ANCESTRAL_KEY;

      const res = await httpClient.get(endpoint, {
        headers: {
          Authorization: `Bearer ${Cookies.get("token")}`,
          "magic-ancestral-key": magicAncestralkey,
        },
      });

      return res.data;
    },
    staleTime: slateTime,
    refetchOnWindowFocus: onWindowFocus,
    refetchInterval: interval,
    refetchOnMount,
    retry,
    retryDelay: attemptIndex => Math.min(1000 * 2 ** attemptIndex, 30000),
  });

  return result;
};

export { useNewQuery };
