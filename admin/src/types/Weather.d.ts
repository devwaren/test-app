
type CurrentWeather = {
    temp_c: number;
    feelslike_c: number;
    condition: {
        text: string;
        icon: string;
    }
}

type Locations = {
    name: string;
    country: string;
    localtime: string;
}

type Weather = {
    current: CurrentWeather;
    location: Locations;
}