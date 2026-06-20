import { useNewQuery, useVideoUrl } from "@/hooks";
import { cyclicRefRemover } from "../../utils/cyclicremover";
import { useRef, useState, lazy } from "react";
const VideoContents = lazy(
  () => import("../SelectiveMovie/Sections/VideoContents.tsx")
);
const VideoTier = lazy(
  () => import("../SelectiveMovie/Sections/VideoTier.tsx")
);

type Props = {
  movieName: string;
};

export default function SelectedMovie({ movieName }: Props) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [isPlaying, setIsPlaying] = useState(true);
  const [isMuted, setIsMuted] = useState(true);
  const { data, isLoading, isError } = useNewQuery<{ movie: Movies }>({
    key: "selected-movie",
    api: `/api/v1/movies/name`,
    name: movieName,
  });

  // Remove cyclic references
  const cleanedSelectedMovie = cyclicRefRemover(data?.movie);

  // Get video URL
  const { videoLink } = useVideoUrl();

  // Handle play/pause toggle
  const handlePlayPause = () => {
    if (videoRef.current) {
      if (isPlaying) {
        videoRef.current.pause();
      } else {
        videoRef.current.play();
      }
      setIsPlaying(!isPlaying);
    }
  };

  // Destructure movie properties with defaults
  const { movie_file = "" } = cleanedSelectedMovie || {};

  // Handle missing video file
  const videoSrc = movie_file ? `${videoLink}${movie_file}` : "";

  // Render loading and error states
  if (isLoading) return <div>Loading...</div>;
  if (isError) return <div>Something went wrong. Please try again later.</div>;

  return (
    <div className="w-fullflex flex-col overflow-y-scroll">
      <div className="relative max-h-[calc(100%-5rem)]">
        <VideoTier
          videoSrc={videoSrc}
          isMuted={isMuted}
          isPlaying={isPlaying}
          videoRef={videoRef}
          setIsMuted={setIsMuted}
          handlePlayPause={handlePlayPause}
          movie={cleanedSelectedMovie!}
        />
      </div>
      <VideoContents movie={cleanedSelectedMovie!} />
    </div>
  );
}
