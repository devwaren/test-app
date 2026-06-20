
type Credentials = {
    email: string;
    password: string;
};

type LoginResponse = {
    user: UserType;
    token: string
}

type UserType = {
    id: string;
    first_name: string;
    last_name: string;
    email: string;
    role: string;
    user_profile: string;
    cover_photo: string;
    bio: string;
}

type AuthCredentials = (credentials: Credentials, setLoading: Dispatch<SetStateAction<boolean>>) => Promise<typeof LoginResponse>