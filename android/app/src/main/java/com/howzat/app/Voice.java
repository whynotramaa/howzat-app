package com.howzat.app;

import android.content.Context;
import android.speech.tts.TextToSpeech;
import java.util.ArrayDeque;
import java.util.Locale;
import java.util.Queue;

final class Voice {
    private static final Locale INDIA = new Locale("en", "IN");

    private final Context context;
    private final Queue<String> waiting = new ArrayDeque<>();
    private TextToSpeech speech;
    private boolean ready;

    Voice(Context context) {
        this.context = context.getApplicationContext();
    }

    synchronized void say(String text) {
        if (ready) {
            speech.speak(text, TextToSpeech.QUEUE_ADD, null, text);
            return;
        }
        waiting.add(text);
        if (speech == null) speech = new TextToSpeech(context, this::started);
    }

    synchronized void hush() {
        waiting.clear();
        if (ready) speech.stop();
    }

    synchronized void close() {
        waiting.clear();
        ready = false;
        if (speech != null) speech.shutdown();
        speech = null;
    }

    private synchronized void started(int status) {
        if (speech == null) return;
        if (status != TextToSpeech.SUCCESS) {
            close();
            return;
        }
        if (speech.setLanguage(INDIA) < TextToSpeech.LANG_AVAILABLE) speech.setLanguage(Locale.ENGLISH);
        ready = true;
        while (!waiting.isEmpty()) say(waiting.remove());
    }
}
