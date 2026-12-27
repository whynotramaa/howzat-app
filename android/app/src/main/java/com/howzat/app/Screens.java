package com.howzat.app;

import android.content.res.AssetManager;
import android.net.Uri;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.util.Map;

final class Screens {
    private static final String POLICY =
            "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'";

    private static final Map<String, String> TYPES = Map.of(
            "html", "text/html",
            "js", "text/javascript",
            "css", "text/css",
            "json", "application/json",
            "wasm", "application/wasm",
            "svg", "image/svg+xml",
            "png", "image/png",
            "webp", "image/webp",
            "woff2", "font/woff2");

    private static final Map<String, String> HEADERS = Map.of(
            "Content-Security-Policy", POLICY,
            "X-Content-Type-Options", "nosniff",
            "Cache-Control", "no-cache");

    private final AssetManager assets;
    private final String origin;

    Screens(AssetManager assets, String origin) {
        this.assets = assets;
        this.origin = origin;
    }

    boolean owns(Uri url) {
        return origin.equals(url.getScheme() + "://" + url.getEncodedAuthority());
    }

    WebResourceResponse answer(WebResourceRequest request) {
        Uri url = request.getUrl();
        String path = url.getPath() == null ? "/" : url.getPath();
        if (!owns(url) || path.startsWith("/api/") || !request.getMethod().equals("GET")) return null;
        String name = path.substring(1);
        InputStream body = open(name);
        if (body == null && extension(name).isEmpty()) {
            name = "index.html";
            body = open(name);
        }
        return body == null ? missing() : respond(name, body);
    }

    private InputStream open(String name) {
        try {
            return assets.open("www/" + name);
        } catch (IOException absent) {
            return null;
        }
    }

    private static WebResourceResponse respond(String name, InputStream body) {
        String type = TYPES.getOrDefault(extension(name), "application/octet-stream");
        String charset = type.startsWith("text/") ? "utf-8" : null;
        return new WebResourceResponse(type, charset, 200, "OK", HEADERS, body);
    }

    private static WebResourceResponse missing() {
        InputStream nothing = new ByteArrayInputStream(new byte[0]);
        return new WebResourceResponse("text/plain", "utf-8", 404, "Not Found", HEADERS, nothing);
    }

    private static String extension(String name) {
        int dot = name.lastIndexOf('.');
        return dot > name.lastIndexOf('/') ? name.substring(dot + 1) : "";
    }
}
