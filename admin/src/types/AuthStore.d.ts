
type AuthStore = {
    authUser: UserType | undefined;
    token: string | undefined;
    SET_USER: (authUser: UserType | undefined) => void;
    SET_TOKEN: (authToken: string | undefined) => void;
    CLEAR_AUTH: () => void;
}

type SetStore = AuthStore['SET_USER'] & AuthStore['SET_TOKEN']