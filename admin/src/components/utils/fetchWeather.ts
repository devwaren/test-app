import axios from "axios";
import { cyclicRefRemover } from "./cyclicremover";

export const fetchWeather = async (key: string) => {
    const apiKey = import.meta.env.VITE_WEATHERAPI_API_KEY;
    const response = await axios.get(
        `https://api.weatherapi.com/v1/current.json?key=${apiKey}&q=${key}&aqi=no`,
        {
            headers: {
                "Content-Type": "application/json",
            },
        }
    );
    return cyclicRefRemover(response.data);
};
