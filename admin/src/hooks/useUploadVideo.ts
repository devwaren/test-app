import { NetworkEndpoint } from "@/types/NetworkEndpoint";
import { useState } from "react";
import { toast } from "react-toastify";

type Props = {
  onClose: () => void;
};
export default function useUploadVideo({ onClose }: Props) {
  const [loading, setLoading] = useState(false);

  const apiEndpoint: NetworkEndpoint = {
    api: `/api/v1/movies`,
    method: "post",
    key: "formKey",
    onSuccess: data => {
      setLoading(false);
      onClose();
      toast.success("Movie added successfully!");
      console.log(data);
    },
    onError: error => {
      setLoading(false);
      toast.error("Failed to add movie. Please try again.");
      console.error(error);
    },
  };

  return { apiEndpoint, loading };
}
