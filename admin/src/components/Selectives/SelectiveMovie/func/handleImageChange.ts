import { SetStateAction } from "react";

type HandleImageProps = {
    e: React.ChangeEvent<HTMLInputElement>
    setVideoFile: React.Dispatch<SetStateAction<File | null>>
}

export const handleImageFileChange = ({ e, setVideoFile }: HandleImageProps) => {
    const file = e.target.files?.[0];
    switch (file?.type) {
        case "image/webp":
        case "image/avif":
            setVideoFile(file);
            break;
        default:
            alert("Please select only WEBP or AVIF file.");
    }
};