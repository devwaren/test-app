import { useState } from "react";
import { useUpload, useImageURL, useMusicUrl } from "@/hooks";

type UploadResponse = {
    file_url?: string;
    status?: string;
    file_name?: string;
    message?: string;
    url?: string;
};

export function useFileUpload(imageApiPath: string, musicApiPath: string, videoApiPath: string) {
    const uploadImageFile = useUpload<UploadResponse>(imageApiPath);
    const uploadMusicFile = useUpload<UploadResponse>(musicApiPath);
    const uploadVideoFile = useUpload<UploadResponse>(videoApiPath);

    const { imageLink } = useImageURL();
    const { musicLink } = useMusicUrl();

    const [uploadedImageUrl, setUploadedImageUrl] = useState<string>("");
    const [prevImageLink, setPrevImageLink] = useState<string | null>(null);

    const [uploadedMusicUrl, setUploadedMusicUrl] = useState<string>("");
    const [prevMusicLink, setPrevMusicLink] = useState<string | null>(null);

    const [uploadedVideoUrl, setUploadedVideoUrl] = useState<string>("");
    const [prevVideoLink, setPrevVideoLink] = useState<string | null>(null);

    const [uploadError, setUploadError] = useState<string | null>(null);

    const handleFileChange = async (
        event: React.ChangeEvent<HTMLInputElement>,
        type: "image" | "mp3" | "video"
    ) => {
        const file = event.target.files?.[0];
        if (!file) return;

        setUploadError(null);

        try {
            let uploadResponse: UploadResponse;

            if (type === "image") {
                uploadResponse = await uploadImageFile(file);
                if (uploadResponse.status === "success" && uploadResponse.file_name) {
                    setUploadedImageUrl(uploadResponse.file_name);
                    setPrevImageLink(imageLink + uploadResponse.file_name);
                }
            } else if (type === "mp3") {
                uploadResponse = await uploadMusicFile(file);
                if (uploadResponse.url) {
                    setUploadedMusicUrl(uploadResponse.url);
                    setPrevMusicLink(musicLink + uploadResponse.url);
                }
            } else if (type === "video") {
                uploadResponse = await uploadVideoFile(file);
                if (uploadResponse.url) {
                    setUploadedVideoUrl(uploadResponse.url);
                    setPrevVideoLink(uploadResponse.url);
                }
            } else {
                throw new Error("Unsupported file type");
            }

            if (!uploadResponse.status || uploadResponse.status !== "success") {
                throw new Error(uploadResponse.message || "Upload failed");
            }
        } catch (error) {
            setUploadError((error as Error).message);
        }
    };

    return {
        uploadedImageUrl,
        prevImageLink,
        uploadedMusicUrl,
        prevMusicLink,
        uploadedVideoUrl,
        prevVideoLink,
        uploadError,
        handleFileChange,
    };
}
