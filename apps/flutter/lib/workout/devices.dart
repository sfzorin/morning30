/// The phone's own voice, speaker and screen lock, as a workout uses them.
/// Nothing here needs a network: the voice is the system's speech synthesis
/// and the cheering crowd travels inside the app.
library;

import 'dart:async';
import 'dart:collection';
import 'dart:math' as math;

import 'package:audioplayers/audioplayers.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_tts/flutter_tts.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import 'session.dart';

/// Speaks through the system voice of a language, one phrase at a time.
class SystemSpeaker implements Speaker {
  /// [language] is a tag such as "ru-RU". [onProblem] receives the label
  /// that explains why nothing is heard, or an empty string once a phrase
  /// has begun.
  SystemSpeaker({required this.language, required this.onProblem});

  final String language;
  final void Function(String label) onProblem;

  final _tts = FlutterTts();
  final _waiting = Queue<String>();
  Future<bool>? _ready;
  bool _speaking = false;
  bool _closed = false;
  int _turn = 0;
  Timer? _watchdog;

  Future<bool> _prepare() async {
    try {
      _tts.setStartHandler(() => onProblem(''));
      _tts.setCompletionHandler(_finished);
      _tts.setErrorHandler((_) {
        onProblem('workout.voice_failed');
        _finished();
      });
      if (defaultTargetPlatform == TargetPlatform.iOS) {
        // Heard with the silent switch on, and over the user's own music.
        await _tts.setIosAudioCategory(IosTextToSpeechAudioCategory.playback, [
          IosTextToSpeechAudioCategoryOptions.mixWithOthers,
        ], IosTextToSpeechAudioMode.voicePrompt);
      }
      // 0.5 is the natural pace of the system voice on both platforms.
      await _tts.setSpeechRate(.5);
      await _tts.setVolume(1);
      if (await _tts.isLanguageAvailable(language) != true) {
        onProblem('workout.voice_engine');
        return false;
      }
      await _tts.setLanguage(language);
      return true;
    } catch (_) {
      onProblem('workout.voice_failed');
      return false;
    }
  }

  @override
  void say(String text) {
    if (_closed) return;
    _waiting.add(text);
    _next();
  }

  Future<void> _next() async {
    if (_speaking || _waiting.isEmpty) return;
    _speaking = true;
    final turn = ++_turn;
    final ready = await (_ready ??= _prepare());
    // A stop may have arrived while the voice was being prepared.
    if (_closed || turn != _turn) return;
    if (!ready || _waiting.isEmpty) {
      _waiting.clear();
      _speaking = false;
      return;
    }
    final text = _waiting.removeFirst();
    // A phrase the system never reports as finished must not hold up the rest.
    _watchdog = Timer(Duration(seconds: 6 + text.length ~/ 4), _finished);
    try {
      await _tts.speak(text);
    } catch (_) {
      onProblem('workout.voice_failed');
      _finished();
    }
  }

  void _finished() {
    if (!_speaking) return;
    _watchdog?.cancel();
    _speaking = false;
    _next();
  }

  @override
  void stop() {
    _waiting.clear();
    _watchdog?.cancel();
    _turn++;
    if (!_speaking) return;
    _speaking = false;
    if (_ready != null) _tts.stop().catchError((_) {});
  }

  void close() {
    stop();
    _closed = true;
  }
}

/// A voice that says nothing, for tests and platforms without speech.
class SilentSpeaker implements Speaker {
  const SilentSpeaker();

  @override
  void say(String text) {}

  @override
  void stop() {}
}

AudioPlayer? _cheer;

/// Plays the cheering, clapping crowd of a finished workout
/// (BigSoundBank #237, CC0), over whatever the user is listening to.
Future<void> playCheer() async {
  try {
    final player = _cheer ??= AudioPlayer();
    await player.setAudioContext(AudioContextConfig(focus: AudioContextConfigFocus.mixWithOthers).build());
    await player.stop();
    await player.play(AssetSource('content/sounds/cheer.mp3'), volume: .9);
  } catch (_) {
    // A phone that cannot play it still shows the fireworks.
  }
}

AudioPlayer? _beep;

/// A tone of 880 Hz for 0.35 s at a quarter of full loudness, as the site
/// makes one with the browser's oscillator; made here as a WAV file.
final Uint8List _beepWav = () {
  const rate = 22050;
  const samples = rate * 35 ~/ 100;
  final data = ByteData(44 + samples * 2);
  void text(int at, String s) {
    for (var i = 0; i < s.length; i++) {
      data.setUint8(at + i, s.codeUnitAt(i));
    }
  }

  text(0, 'RIFF');
  data.setUint32(4, 36 + samples * 2, Endian.little);
  text(8, 'WAVE');
  text(12, 'fmt ');
  data.setUint32(16, 16, Endian.little);
  data.setUint16(20, 1, Endian.little); // PCM
  data.setUint16(22, 1, Endian.little); // mono
  data.setUint32(24, rate, Endian.little);
  data.setUint32(28, rate * 2, Endian.little);
  data.setUint16(32, 2, Endian.little);
  data.setUint16(34, 16, Endian.little);
  text(36, 'data');
  data.setUint32(40, samples * 2, Endian.little);
  for (var i = 0; i < samples; i++) {
    // A few milliseconds of fade at each end keep the tone from clicking.
    final edge = math.min(1.0, math.min(i, samples - i) / (rate * .005));
    final v = .25 * edge * math.sin(2 * math.pi * 880 * i / rate);
    data.setInt16(44 + i * 2, (v * 32767).round(), Endian.little);
  }
  return data.buffer.asUint8List();
}();

/// Sounds the end of a timed exercise, over whatever the user is listening to.
Future<void> playBeep() async {
  try {
    final player = _beep ??= AudioPlayer();
    await player.setAudioContext(AudioContextConfig(focus: AudioContextConfigFocus.mixWithOthers).build());
    await player.stop();
    await player.play(BytesSource(_beepWav, mimeType: 'audio/wav'));
  } catch (_) {
    // A phone that cannot play it still shows the time is up.
  }
}

/// A short vibration: a light tap, or a firm one for a new exercise.
void buzzPhone({required bool strong}) {
  (strong ? HapticFeedback.mediumImpact() : HapticFeedback.lightImpact()).catchError((_) {});
}

/// Keeps the screen from locking while a workout runs.
void keepScreenOn(bool on) {
  WakelockPlus.toggle(enable: on).catchError((_) {});
}
