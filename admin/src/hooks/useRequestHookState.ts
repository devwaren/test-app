import { useState } from "react";

const useRequestSongState = () => {
  const [title, setTitle] = useState("");
  const [artist, setArtist] = useState("");
  const [loading, setLoading] = useState(false);

  return {
    title,
    setTitle,
    artist,
    setArtist,
    loading,
    setLoading,
  };
};

export { useRequestSongState };
