// SelectiveConcert.tsx
import { useRef, useState, lazy } from "react";
import { useParams } from "@tanstack/react-router";
import { useImageURL, useNewQuery } from "@/hooks";
import Spinner from "@/components/Spinner/Spinner";
import { cyclicRefRemover } from "@/components/utils/cyclicremover";
const ConcertVideo = lazy(() => import("./Sections/ConcertVideo.tsx"));

export default function SelectiveConcert() {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [isPlaying, setIsPlaying] = useState(true);
  const [isMuted, setIsMuted] = useState(true);
  const { concertName } = useParams({
    from: "/dashboard/concert/$concertName",
  });

  const { data, isLoading, isError } = useNewQuery<{ concert: Concert }>({
    key: "selected-concert",
    api: "/api/v1/concerts/name",
    name: concertName,
  });

  const concert = cyclicRefRemover(data?.concert) || null;
  const { imageLink } = useImageURL();

  const handlePlayPause = () => {
    if (videoRef.current) {
      if (isPlaying) videoRef.current.pause();
      else videoRef.current.play();
      setIsPlaying(!isPlaying);
    }
  };

  const handleToggleMute = () => {
    if (videoRef.current) {
      videoRef.current.muted = !isMuted;
      setIsMuted(!isMuted);
    }
  };

  if (isLoading) return <Spinner />;
  if (isError) return <div>Something went wrong</div>;
  if (!concert) return <div>No video data available</div>;

  const { title = "Unknown Title", details, image= "" } = concert;

  const imgSrc = image ? `${imageLink}${image}` : "";

  return (
    <>
      <div className="rounded-md overflow-hidden">
        <ConcertVideo
          videoRef={videoRef}
          isMuted={isMuted}
          isPlaying={isPlaying}
          handlePlayPause={handlePlayPause}
          handleToggleMute={handleToggleMute}
          concert={concert}
        />
      </div>
      <div className="bg-yellow-100 dark:bg-gray-800 p-4 rounded-md mt-4 text-black dark:text-white flex gap-4">
        <div className="w-1/4">
          <img src={imgSrc} alt={title} className="w-full" />
        </div>
        <div className="flex flex-col justify-center">
          <h3 className="my-2">Concert Title: {title}</h3>
          {details.map((detail, i) => (
            <p key={i}>{detail}</p>
          ))}
          <p></p>
        </div>
      </div>
    </>
  );
}
