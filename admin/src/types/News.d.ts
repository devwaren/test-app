type News = {
    news_image: string;
    title: string;
    category?: string;
    content?: string[];
    others?: string;
    writer?: string;
    sources?: string[];

} & Partial<Shared>