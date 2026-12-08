/// A program as a file: handing it to the system to keep or send, and
/// reading one the user picks.
library;

import 'dart:io';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/widgets.dart';
import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart' show ShareParams, SharePlus;

/// Hands a program's JSON to the system, to save it or send it somewhere.
/// [origin] is the place on screen it was asked from.
typedef ProgramFileShare = Future<void> Function(String json, Rect origin);

Future<void> shareProgramFile(String json, Rect origin) async {
  final file = File(p.join((await getTemporaryDirectory()).path, 'workout.json'));
  await file.writeAsString(json);
  await SharePlus.instance.share(
    ShareParams(
      files: [XFile(file.path, mimeType: 'application/json')],
      sharePositionOrigin: origin,
    ),
  );
}

/// Lets the user pick a program file and gives its text; nothing when they
/// pick none.
typedef ProgramFilePick = Future<String?> Function();

Future<String?> pickProgramFile() async {
  final file = await openFile(
    acceptedTypeGroups: const [
      XTypeGroup(
        label: 'JSON',
        extensions: ['json'],
        mimeTypes: ['application/json'],
        uniformTypeIdentifiers: ['public.json'],
      ),
    ],
  );
  return file?.readAsString();
}
