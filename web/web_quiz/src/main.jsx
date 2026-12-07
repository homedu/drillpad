import React from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from 'react-router-dom';
import AppRoutes from "./Routes";
import Providers from './providers';

const root = createRoot(document.getElementById("root"));
root.render(
    <React.StrictMode>
        <Providers>
            <BrowserRouter>
                <AppRoutes />
            </BrowserRouter>
        </Providers>
    </React.StrictMode>
);