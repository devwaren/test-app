import { useCallback } from "react";
import { useNewMutation } from "./useNewMutation";

const useUpload = <T,>(api: string): ((file: File) => Promise<T>) => {
  const { mutateAsync } = useNewMutation({
    key: `upload-${api}`,
    api,
    method: "post",
  });

  const uploadFile = useCallback(
    async (file: File): Promise<T> => {
      const formData = new FormData();
      formData.append("file", file);

      try {
        const response = await mutateAsync(formData);
        return response as T;
      } catch (error) {
        throw new Error((error as Error).message);
      }
    },
    [mutateAsync]
  );

  return uploadFile;
};

export { useUpload };
