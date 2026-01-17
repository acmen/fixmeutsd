/// <reference types="vite/client" />
declare global {
    interface Window {
        go: {
            main: {
                App: {
                    Greet: (count: number) => Promise<number>;
                };
            };
        };
    }
}

export {};