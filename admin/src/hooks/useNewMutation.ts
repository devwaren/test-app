import { useMutation, UseMutationResult, useQueryClient } from "@tanstack/react-query";
import { useHttp } from "./useHttp";
import Cookies from "js-cookie";

type HttpMethod = "put" | "post" | "delete" | "patch";

type MutationOptions<TData, TError> = {
  key: string;
  api: string;
  method?: HttpMethod;
  data?: string;
  onSuccess?: (data: TData) => void;
  onError?: (error: TError) => void;
};

export const useNewMutation = <TData, TError>({
  key,
  api,
  method = "post",
  data,
  onSuccess,
  onError,
}: MutationOptions<TData, TError>): UseMutationResult<TData, TError, any> => {
  const { httpClient } = useHttp();
  const queryClient = useQueryClient(); // Store queryClient instance

  const mutation = useMutation<TData, TError, any>({
    mutationKey: [key], // Ensure mutationKey is an array
    mutationFn: async (payload): Promise<TData> => {
      if (!api) {
        throw new Error("The 'api' endpoint is required.");
      }

      const url = `${api}${data ? `/${data}` : ""}`;

      const headers: Record<string, string> = {
        Authorization: `Bearer ${Cookies.get("token") || ""}`,
        "magic-ancestral-key": import.meta.env.VITE_MAGIC_ANCESTRAL_KEY,
        "Content-Type": "multipart/form-data",
      };

      if (!(payload instanceof FormData)) {
        headers["Content-Type"] = "application/json";
      }

      const response = await httpClient({
        method,
        url,
        headers,
        data: method === "delete" ? undefined : payload,
      });

      return response.data;
    },
    onSuccess: data => {
      onSuccess ? onSuccess(data) : console.log("Mutation successful:", data);
      queryClient.invalidateQueries({ queryKey: [key] }); // Fix query key validation
    },
    onError: error => {
      onError ? onError(error) : console.error("Mutation failed:", error);
    },
  });

  return mutation;
};
