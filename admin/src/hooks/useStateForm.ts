import { useState } from "react";
import { toast } from "react-toastify";
import { NetworkEndpoint } from "@/types/NetworkEndpoint";

type API = `/api/${string}`;
type Methods = "post" | "put" | "delete" | "patch";

type Notify = {
  onSuccess?: string;
  onError?: string;
};

type UseApiFormProps = {
  api: API;
  method: Methods;
  key: string;
  notify?: Notify;
  onClose?: () => void;
};

export function useStateForm<T>({
  api,
  method,
  key,
  notify = {
    onSuccess: "Action completed successfully!",
    onError: "Something went wrong. Please try again.",
  },
  onClose,
}: UseApiFormProps) {
  const [loading, setLoading] = useState(false);

  const apiEndpoint: NetworkEndpoint = {
    api,
    method,
    key,
    onSuccess: (data: T) => {
      setLoading(false);
      toast.success(notify.onSuccess);
      console.log("API Success:", data);

      // ✅ Close modal only if `onClose` exists
      if (onClose) {
        console.log("Closing modal...");
        onClose();
      }
    },
    onError: error => {
      setLoading(false);
      toast.error(notify.onError);
      console.error("API Error:", error);
    },
  };

  return { apiEndpoint, loading };
}
