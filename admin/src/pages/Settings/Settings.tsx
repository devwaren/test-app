import { cyclicRefRemover, Form } from "@/components";
import { useHttp, useNewQuery } from "@/hooks";
import Cookies from "js-cookie";
import { useMutation } from "@tanstack/react-query";
import { useRef, useState, useEffect } from "react";
import { addSeconds } from "date-fns";
import { useEnableStore } from "@/stores"; // Correct import path for Zustand store

export default function Settings() {
  const { httpClient } = useHttp();
  const { data, isLoading, isError } = useNewQuery<{ settings: Setting }>({
    key: "settings",
    api: "/api/settings",
  });
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [isPlaying, setIsPlaying] = useState<boolean>(false);

  // Retrieve and set the state from Zustand store
  const { enable, setEnable, loadEnableFromCookies } = useEnableStore();

  // Initialize state with cookies or defaults
  useEffect(() => {
    loadEnableFromCookies();
  }, [loadEnableFromCookies]);

  const token = Cookies.get("authToken");

  const cleanedSettings = cyclicRefRemover(data?.settings) || null;
  const magicAncestralKey = import.meta.env.VITE_MAGIC_ANCESTRAL_KEY;

  const mutation = useMutation({
    mutationFn: async (updatedSettings: Partial<Setting>) => {
      if (!cleanedSettings) throw new Error("Settings not found");

      const response = await httpClient.put(
        `/api/settings/${cleanedSettings.id}`,
        { ...cleanedSettings, ...updatedSettings },
        {
          headers: {
            Authorization: `Bearer ${token}`,
            "magic-ancestral-key": magicAncestralKey,
            "Content-Type": "application/json",
          },
        }
      );

      if (!response.status) {
        throw new Error(`Failed to update settings: ${response.statusText}`);
      }

      return response;
    },
    onSuccess: () => {
      alert("Settings updated successfully!");
    },
    onError: (error: any) => {
      console.error(error);
      alert("An error occurred while updating settings");
    },
  });

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    const formData = new FormData(e.currentTarget);
    const updatedSettings: Partial<Setting> = {
      zeno_url: formData.get("zeno_url") as string,
      enable: enable, // Directly use Zustand state here
    };

    // Use `date-fns` to add a delay (e.g., save after 5 seconds)
    const delay = 5; // 5 seconds delay
    const scheduledTime = addSeconds(new Date(), delay); // Add 5 seconds to the current time

    // Calculate the remaining time until the scheduled time
    const remainingTime = scheduledTime.getTime() - new Date().getTime();

    // Delay saving the settings by the remaining time
    setTimeout(() => {
      mutation.mutate(updatedSettings); // Trigger the save action after delay
    }, remainingTime);
  };

  useEffect(() => {
    if (data?.settings) {
      // Ensure enable values are set properly after settings are loaded
      const { show_votes, weather, darkmode, particles } = data.settings.enable;
      setEnable({
        show_votes: show_votes ?? false,
        weather: weather ?? false,
        darkmode: darkmode ?? false,
        particles: particles ?? false,
      });
    }
  }, [data, setEnable]);

  if (isLoading) return <div>Loading...</div>;
  if (isError) return <div>Error...</div>;
  const { zeno_url } = cleanedSettings!;
  const { show_votes, weather, darkmode, particles } = enable;

  const togglePlay = () => {
    const audioElement = audioRef.current;
    if (audioElement) {
      if (audioElement.paused) {
        audioElement.play();
        setIsPlaying(true);
      } else {
        audioElement.pause();
        setIsPlaying(false);
      }
    }
  };

  const handleCheckboxChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, checked } = e.target;
    setEnable({ [name]: checked }); // Update the Zustand state
  };

  return (
    <Form onSubmit={handleSubmit} className="space-y-6 grid grid-cols-2 gap-4">
      <div className="space-y-4">
        <div className="grid text-base gap-2">
          <label htmlFor="zeno-url">Zeno URL</label>
          <input
            type="text"
            id="zeno-url"
            name="zeno_url"
            className="input py-1.5 px-3 rounded-md text-black"
            placeholder="https://zeno.com"
            defaultValue={zeno_url}
          />
        </div>
        <div className="space-y-2">
          <p>Settings (Optional)</p>
          <div className="w-full h-[1px] bg-gray-300"></div>
          <div className="flex justify-around text-sm gap-2">
            <div className="flex items-center gap-2">
              <label htmlFor="show-votes">Enable Show Votes</label>
              <input
                type="checkbox"
                id="show-votes"
                name="show_votes"
                className="input w-5 h-5"
                checked={show_votes}
                onChange={handleCheckboxChange}
              />
            </div>
            <div className="flex items-center gap-2">
              <label htmlFor="weather">Enable Weather Widget</label>
              <input
                type="checkbox"
                id="weather"
                name="weather"
                className="input w-5 h-5"
                checked={weather}
                onChange={handleCheckboxChange}
              />
            </div>
            <div className="flex items-center gap-2">
              <label htmlFor="darkmode">Enable Dark Mode</label>
              <input
                type="checkbox"
                id="darkmode"
                name="darkmode"
                className="input w-5 h-5"
                checked={darkmode}
                onChange={handleCheckboxChange}
              />
            </div>
            <div className="flex items-center gap-2">
              <label htmlFor="particles">Enable Particles</label>
              <input
                type="checkbox"
                id="particles"
                name="particles"
                className="input w-5 h-5"
                checked={particles}
                onChange={handleCheckboxChange}
              />
            </div>
          </div>
        </div>
        <div>
          <button
            type="submit"
            className="btn bg-yellow-300 text-black px-2 py-1 rounded-md"
            disabled={mutation.isPending}>
            {mutation.isPending ? "Saving..." : "Save"}
          </button>
        </div>
      </div>
      <div>
        <p className="mb-2">Play Radio Test</p>
        <button
          type="button"
          onClick={togglePlay}
          className="bg-gray-500 p-4 w-14 h-14 rounded-full text-2xl flex items-center justify-center">
          <i className={"bx " + (isPlaying ? "bx-pause" : "bx-play")}></i>
        </button>
        <audio ref={audioRef}>
          <source src={zeno_url} type="audio/mpeg" />
          Your browser does not support the audio element.
        </audio>
      </div>
    </Form>
  );
}
