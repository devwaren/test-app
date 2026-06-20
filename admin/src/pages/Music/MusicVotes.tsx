import { AddSpotifyMusic } from "@/components";
import { Mapper } from "@/components/Fields";
import { useFetchMusic, useMusicUrl } from "@/hooks";
import { useEffect, useState, useCallback } from "react";

type Props = {};

export default function MusicVotes({}: Props) {
  const [audio, setAudio] = useState<HTMLAudioElement | null>(null);
  const [activeSongId, setActiveSongId] = useState<string | null>(null);
  const [isActiveSongPlaying, setIsActiveSongPlaying] = useState(false);
  const [showAddMusicModal, setShowAddMusicModal] = useState(false);
  const { musicLink } = useMusicUrl();

  const { music, isLoading, isError } = useFetchMusic();

  useEffect(() => {
    const newAudio = new Audio();
    setAudio(newAudio);
    setIsActiveSongPlaying(true);

    return () => {
      newAudio.pause();
      setAudio(null);
      setIsActiveSongPlaying(false);
    };
  }, []);

  const handlePlay = useCallback(
    (musicUrl: string, songId: string) => {
      if (audio) {
        if (activeSongId === songId) {
          audio.pause();
          setActiveSongId(null);
        } else {
          audio.src = musicLink + musicUrl;
          audio
            .play()
            .then(() => setActiveSongId(songId))
            .catch(err => console.error("Error playing audio:", err));
        }
      }
      return undefined;
    },
    [audio, activeSongId]
  );

  if (isLoading) return <div>Loading...</div>;
  if (isError) return <div>Error</div>;

  const handleToggle = () => setShowAddMusicModal(prev => !prev);

  return (
    <div>
      {showAddMusicModal && <AddSpotifyMusic onClose={handleToggle} />}
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic POP 30 Music Votes
      </h1>
      <p className="my-4">List of Spotify Music in POP 30</p>
      <button
        onClick={handleToggle}
        className="my-4 px-4 py-2 bg-green-500 text-black rounded-md">
        <span className="bx bxl-spotify"></span> Add Music
      </button>
      <div className="grid grid-cols-2 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        <Mapper array={music}>
          {item => (
            <div key={item.id} className="flex justify-between items-center">
              <div className="flex items-center space-x-4">
                <img
                  src={item.music_image}
                  alt={item.title}
                  className="w-24 rounded-md object-cover"
                />
                <div>
                  <p>{item.title}</p>
                  <p>{item.artist}</p>
                </div>
              </div>
              <div className="flex items-center space-x-4">
                <p className="font-impact">{item.votes}</p>
                <button
                  className={`px-4 py-2 rounded-[5px] ${
                    activeSongId === item.id && isActiveSongPlaying
                      ? "bg-red-400 text-white animate-pulse"
                      : "bg-yellow-100 dark:bg-yellow-300 text-black"
                  }`}
                  onClick={() => handlePlay(item.music_url, item.id)}>
                  {activeSongId === item.id ? "Pause" : "Play"}
                </button>
              </div>
            </div>
          )}
        </Mapper>
      </div>
    </div>
  );
}
