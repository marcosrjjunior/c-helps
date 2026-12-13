export interface User {
    id: number;
    name: string;
    nickname: string;
    avatar: string | null;
    points: number;
    created_at: string;
    questions_count?: number;
    answers_count?: number;
    questions?: Question[];
    answers?: Answer[];
}

export interface Tag {
    id: number;
    name: string;
}

export interface Question {
    id: number;
    user_id: number;
    title: string;
    text: string;
    created_at: string;
    updated_at: string;
    user?: User;
    tags?: Tag[];
    answers?: Answer[];
    answers_count?: number;
    answers_points?: number;
}

export interface Answer {
    id: number;
    question_id: number;
    user_id: number;
    points: number;
    text: string;
    created_at: string;
    user?: User;
    question?: Question;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    first_page_url: string;
    total: number;
}

export interface SharedProps {
    name: string;
    company: string;
    auth: { user: User | null };
    [key: string]: unknown;
}
