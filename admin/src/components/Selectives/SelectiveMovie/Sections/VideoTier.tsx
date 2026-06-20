type Props = {
  videoSrc: string;
  isMuted: boolean;
  isPlaying: boolean;
  videoRef: React.RefObject<HTMLVideoElement>;
  setIsMuted: React.Dispatch<React.SetStateAction<boolean>>;
  handlePlayPause: () => void;
  movie: Movies;
};
export default function VideoTier({
  videoRef,
  videoSrc,
  isMuted,
  isPlaying,
  setIsMuted,
  handlePlayPause,
  movie,
}: Props) {
  const {
    title,
    content,
    location_cinema,
    screening_time,
    advanced_screening_date,
  } = movie;

  return (
    <>
      <div className="absolute top-0 left-0 w-full h-full bg-black">
        <video
          ref={videoRef}
          className="absolute top-0 left-0 w-full h-full object-cover"
          autoPlay
          muted={isMuted}
          loop
          preload="metadata"
          playsInline>
          {videoSrc ? (
            <source src={videoSrc} type="video/mp4" />
          ) : (
            <p>Your browser does not support the video tag.</p>
          )}
          <track
            src="captions_en.vtt"
            kind="captions"
            srcLang="en"
            label="English Captions"
          />
        </video>
      </div>
      <div className="grid md:grid-cols-2 xl:grid-cols-3 relative z-10 px-4 bg-gradient-to-br pt-30 lg:pt-20 from-gray-500 via-gray-600/40 dark:from-gray-600 dark:via-gray-500/40 to-transparent w-full h-full items-end pb-16">
        <div>
          <div className="grid gap-2">
            <img
              src="/posters/radioboxoffice.webp"
              alt="RBO logo"
              className="w-24 md:w-40 max-w-40"
              loading="lazy"
            />
            <p className="mt-2 text-gray-200">Advanced Screening of</p>
            <h1 className="text-2xl lg:text-4xl font-semibold bg-gradient-to-tr from-gray-400 to-white bg-clip-text text-transparent py-2">
              {title}
            </h1>
            <div className="flex items-center">
              <i className="bx bx-chevron-left"></i>
              <div className="w-full h-[1px] bg-gray-400"></div>
              <i className="bx bx-chevron-right"></i>
            </div>
            <div className="my-4 text-sm md:text-base text-gray-300">
              {content.map((item, index) => (
                <p key={index}>{item.slice(0, 248) + "..."}</p>
              ))}
              {location_cinema && screening_time && advanced_screening_date && (
                <>
                  <p className="mt-4">{location_cinema}</p>
                  <p>
                    {advanced_screening_date} at {screening_time}
                  </p>
                </>
              )}
            </div>
            <div className="flex gap-2 relative">
              <button
                aria-label="Play/Pause"
                className={`border border-transparent py-2 px-4 w-full md:w-1/3 h-fit rounded my-2 ${
                  isPlaying ? "bg-red-500 animate-pulse" : "border-yellow-200"
                }`}
                onClick={handlePlayPause}>
                <i
                  className={`bx ${
                    isPlaying ? "bx-pause" : "bx-play"
                  } mr-2`}></i>
                {isPlaying ? "Pause Trailer" : "Play Trailer"}
              </button>
              <button
                aria-label="Mute/Unmute"
                className={`border py-2 px-4 w-14 rounded h-fit my-2 ${
                  isMuted
                    ? "text-gray-400 border-gray-400"
                    : "border-yellow-200 text-yellow-200"
                }`}
                onClick={() => setIsMuted(!isMuted)}>
                <i
                  className={`bx ${
                    isMuted ? "bx-volume-mute" : "bx-volume-full"
                  }`}></i>
              </button>
            </div>
            <div>
              <p className="text-sm md:text-base">Brought to you by:</p>
              <img
                className="w-10 md:w-16 max-w-16 my-4"
                src="/magic.webp"
                alt="Sponsor Logo"
                loading="lazy"
              />
            </div>
          </div>
        </div>
        <div className="md:col-span-1 lg:col-span-2 hidden md:block"></div>
      </div>
    </>
  );
}
