import { motion } from "framer-motion";
import dayjs from "dayjs";
import { useImageURL, useVideoUrl } from "@/hooks";

type Props = {
  videoRef: React.RefObject<HTMLVideoElement>;
  isMuted: boolean;
  isPlaying: boolean;
  handlePlayPause: VoidFunction;
  handleToggleMute: VoidFunction;
  concert: Concert;
};

export default function ConcertVideo({
  videoRef,
  isMuted,
  isPlaying,
  handlePlayPause,
  handleToggleMute,
  concert,
}: Props) {
  const { videoLink } = useVideoUrl();
  const { imageLink } = useImageURL();

  const {
    title = "Unknown Title",
    venue = "Unknown Venue",
    day = "",
    band = "Unknown Band",
    video_url = "",
    image = "",
  } = concert || {};

  const formattedDay = dayjs(day, "MM-DD-YYYY").format("dddd, MMMM DD, YYYY");
  const videoSrc = video_url ? `${videoLink}${video_url}` : "";
  const imgSrc = image ? `${imageLink}${image}` : "";

  const playPauseIcon = isPlaying ? "bx bx-pause" : "bx bx-play";
  const muteToggleIcon = isMuted ? "bx bx-volume-mute" : "bx bx-volume-full";

  return (
    <section className="w-full h-[40em] relative flex flex-col items-center justify-center overflow-hidden">
      {/* Background Overlay */}
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 0.6 }}
        transition={{ duration: 1.5 }}
        className="w-full h-full bg-gradient-to-t from-black to-yellow-500 dark:to-gray-600 absolute top-0 left-0 z-10 pointer-events-none"></motion.div>

      {/* Video Background */}
      <video
        ref={videoRef}
        className="absolute top-0 left-0 w-full h-full object-cover"
        autoPlay={isPlaying}
        muted={isMuted}
        loop
        preload="metadata"
        poster={imgSrc}
        playsInline>
        {/* Multi-Resolution Sources */}
        <source
          src={`${videoSrc}?res=720`}
          type="video/mp4"
          media="(max-width: 768px)"
        />
        <source
          src={`${videoSrc}?res=1080`}
          type="video/mp4"
          media="(min-width: 769px)"
        />
        <p>Your browser does not support the video tag.</p>
        <track
          src="captions_en.vtt"
          kind="captions"
          srcLang="en"
          label="English Captions"
        />
      </video>

      {/* Content */}
      <div className="relative flex items-center justify-center h-full z-20">
        <motion.div
          initial={{ opacity: 0, y: 50 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 1 }}
          className="flex flex-col items-center text-center space-y-4">
          <div>
            {/* Logo and Text */}
            <div className="flex items-center gap-2 text-white my-5">
              <img
                src="/magic.webp"
                alt="Magic logo"
                className="w-16 lg:w-[60px] max-w-[60px]"
              />
              <div className="text-left leading-5 text-lg">
                <motion.p
                  initial={{ opacity: 0, x: -50 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 1, delay: 0.4 }}
                  className="font-semibold bg-gradient-to-tr from-yellow-400 to-white bg-clip-text text-transparent">
                  Magic Concert
                </motion.p>
                <motion.p
                  initial={{ opacity: 0, x: 50 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 1, delay: 0.5 }}
                  className="text-md">
                  Presents
                </motion.p>
              </div>
            </div>

            {/* Event Details */}
            <motion.p
              initial={{ opacity: 0, x: -50 }}
              animate={{ opacity: 1, x: 0 }}
              transition={{ duration: 1, delay: 0.5 }}
              className="text-lg md:text-3xl text-white font-semibold">
              {formattedDay}
            </motion.p>
            <motion.p
              initial={{ opacity: 0, x: 50 }}
              animate={{ opacity: 1, x: 0 }}
              transition={{ duration: 1, delay: 0.6 }}
              className="text-sm sm:text-base md:text-2xl text-white">
              {band}
            </motion.p>
          </div>

          {/* Title and Venue */}
          <motion.h1
            initial={{ opacity: 0, scale: 0.8 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ duration: 1, delay: 0.8 }}
            className="font-impact text-2xl sm:text-5xl md:text-7xl text-white">
            {title}
          </motion.h1>
          <motion.p
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 1, delay: 1 }}
            className="text-sm md:text-lg lg:text-xl text-white">
            {venue}
          </motion.p>

          {/* Controls */}
          <div className="flex gap-6 items-center mt-6">
            <button
              className="w-10 h-10 rounded-full bg-white flex items-center justify-center cursor-pointer"
              onClick={handlePlayPause}
              aria-label={isPlaying ? "Pause Video" : "Play Video"}>
              <i className={`${playPauseIcon} text-xl text-black`}></i>
            </button>
            <button
              className="w-10 h-10 rounded-full bg-white flex items-center justify-center cursor-pointer"
              onClick={handleToggleMute}
              aria-label={isMuted ? "Unmute Video" : "Mute Video"}>
              <i className={`${muteToggleIcon} text-xl text-black`}></i>
            </button>
          </div>
        </motion.div>
      </div>
    </section>
  );
}
