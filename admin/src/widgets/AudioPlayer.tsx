import { useEffect, useRef, useState } from "react";

type Props = {};

export default function AudioPlayer({}: Props) {
  const [isPlaying, setIsPlaying] = useState(false);
  const audioRef = useRef<HTMLAudioElement | null>(null);

  const togglePlay = () => {
    const audioElement = audioRef.current;
    if (audioElement) {
      if (isPlaying) {
        audioElement.pause();
      } else {
        audioElement.play();
      }
      setIsPlaying(prev => !prev);
    }
  };

  useEffect(() => {
    const audioElement = audioRef.current;
    const handleAudioEnd = () => setIsPlaying(false);

    if (audioElement) {
      audioElement.addEventListener("ended", handleAudioEnd);
    }

    return () => {
      if (audioElement) {
        audioElement.removeEventListener("ended", handleAudioEnd);
      }
    };
  }, []); // Empty dependency array ensures this effect runs once when component mounts

  return (
    <>
      {/* Live Radio Player */}
      <div className="flex items-center bg-yellow-100/70 dark:bg-slate-700 justify-between w-full rounded-md border-gray-600 border overflow-hidden ">
        <div className="w-1/5">
          <img
            src="/magic-headphone.jpg"
            alt="Magic Headphone"
            className="w-full"
          />
        </div>
        <div className="flex-1 px-4">
          <p>Play Live Radio</p>
          <p className="text-sm">Listening live on Magic 89.9</p>
        </div>
        <div className="flex items-center gap-2 px-4">
          {/* Play/Pause Button */}
          <div
            onClick={togglePlay}
            className="cursor-pointer"
            aria-label={isPlaying ? "Pause Live Radio" : "Play Live Radio"}
            role="button">
            {isPlaying ? (
              <i className="bx bx-pause text-[2rem] animate-pulse border-2 border-gray-500 rounded-full p-1"></i>
            ) : (
              <i className="bx bx-play text-[2rem] animate-pulse border-2 border-gray-500 dark:border-yellow-300 rounded-full p-1 text-gray-600 dark:text-yellow-300"></i>
            )}
          </div>
        </div>
      </div>
      <audio ref={audioRef} src="https://stream.zeno.fm/hcbrvvfd938uv" />
    </>
  );
}
