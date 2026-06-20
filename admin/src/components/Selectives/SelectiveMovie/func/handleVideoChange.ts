import { SetStateAction } from "react";

type HandleVideoProps = {
    e: React.ChangeEvent<HTMLInputElement>
    setVideoFile: React.Dispatch<SetStateAction<File | null>>
}

export const handleVideoFileChange = ({ e, setVideoFile }: HandleVideoProps) => {
    const file = e.target.files?.[0];
    if (file && file.type === "video/mp4") {
        setVideoFile(file);
    } else {
        alert("Please select a valid MP4 file.");
    }
};