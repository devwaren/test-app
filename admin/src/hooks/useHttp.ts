import { HTTP_RESPONSES } from "@/constants";
import { httpClient } from "@/server/api/axios";
import { AxiosError } from "axios";
import { toast } from "react-toastify";

const useHttp = () => {
  const handleApiError = (error: AxiosError): string | number => {
    if (error instanceof AxiosError) {
      const statusCpde = error.response?.status;

      if (statusCpde === HTTP_RESPONSES.UNAUTHORIZED) {
        return toast.error("Unauthorized", { autoClose: 5000 });
      }
    }

    return toast.error("Something went wrong", { autoClose: 5000 });
  };

  return {
    httpClient,
    handleApiError,
  };
};

export { useHttp };
