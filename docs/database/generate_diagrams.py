"""Generate database class diagrams from this repository's ordered SQL migrations.

This intentionally supports the DDL forms used here, not arbitrary PostgreSQL SQL.
Unknown top-level DDL or ALTER operations fail rather than silently changing the diagram.
Run from any directory: python docs/database/generate_diagrams.py
"""

from collections import OrderedDict
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]
OUT = Path(__file__).resolve().parent


def split_sql(text, delimiter):
    """Split outside strings, dollar-quoted bodies and nested parentheses."""
    result, start, depth, i = [], 0, 0, 0
    while i < len(text):
        char = text[i]
        if char == "'":
            i += 1
            while i < len(text):
                if text[i] == "'":
                    if i + 1 < len(text) and text[i + 1] == "'":
                        i += 2
                        continue
                    break
                i += 1
        elif char == '$' and (m := re.match(r'\$\w*\$', text[i:])):
            end = text.find(m[0], i + len(m[0]))
            assert end >= 0, 'Unterminated dollar quote'
            i = end + len(m[0]) - 1
        elif char == '(':
            depth += 1
        elif char == ')':
            depth -= 1
        elif char == delimiter and depth == 0:
            result.append(text[start:i].strip())
            start = i + 1
        i += 1
    result.append(text[start:].strip())
    return [part for part in result if part]


def compact(text):
    return re.sub(r'\s+', ' ', text).strip()


def add_definition(table, definition):
    if re.match(r'(CONSTRAINT|PRIMARY KEY|UNIQUE|FOREIGN KEY|CHECK)\b', definition):
        table['constraints'].append(definition)
    else:
        name, body = definition.split(' ', 1)
        assert name not in table['columns'], name
        table['columns'][name] = body


def load_schema():
    tables, indexes = OrderedDict(), OrderedDict()
    migrations = sorted((ROOT / 'migrations').glob('*.up.sql'))
    for path in migrations:
        # Migration comments do not contain SQL strings spanning comment lines.
        source = re.sub(r'--[^\n]*', '', path.read_text(encoding='utf-8-sig'))
        for statement in split_sql(source, ';'):
            sql = compact(statement)
            if m := re.fullmatch(r'CREATE TABLE (?:IF NOT EXISTS )?(\w+) \((.*)\)', sql):
                name, body = m.groups()
                assert name not in tables, name
                table = tables[name] = dict(columns=OrderedDict(), constraints=[], source=path.name)
                for definition in split_sql(body, ','):
                    add_definition(table, definition)
            elif m := re.fullmatch(r'ALTER TABLE (\w+) (.*)', sql):
                table = tables[m[1]]
                for operation in split_sql(m[2], ','):
                    if m2 := re.fullmatch(r'ADD COLUMN (?:IF NOT EXISTS )?(.*)', operation):
                        add_definition(table, m2[1])
                    elif operation.startswith('ADD CONSTRAINT '):
                        table['constraints'].append(operation[4:])
                    elif m2 := re.fullmatch(r'DROP CONSTRAINT (?:IF EXISTS )?(\w+)', operation):
                        constraint = m2[1]
                        table['constraints'] = [c for c in table['constraints'] if not c.startswith('CONSTRAINT ' + constraint + ' ')]
                        # The two dropped implicit constraints in this migration set.
                        if constraint == 'users_username_key':
                            table['columns']['username'] = table['columns']['username'].replace(' UNIQUE', '')
                        elif constraint == 'video_topics_topic_id_fkey':
                            table['columns']['topic_id'] = re.sub(r' REFERENCES .*', '', table['columns']['topic_id'])
                    elif m2 := re.fullmatch(r'DROP COLUMN (\w+)', operation):
                        del table['columns'][m2[1]]
                    elif m2 := re.fullmatch(r'RENAME COLUMN (\w+) TO (\w+)', operation):
                        table['columns'] = OrderedDict((m2[2] if k == m2[1] else k, v) for k, v in table['columns'].items())
                    elif m2 := re.fullmatch(r'ALTER COLUMN (\w+) (DROP NOT NULL|SET NOT NULL|DROP DEFAULT)', operation):
                        column, action = m2.groups()
                        value = table['columns'][column]
                        if action == 'DROP NOT NULL':
                            value = value.replace(' NOT NULL', '')
                        elif action == 'SET NOT NULL':
                            value = value.replace(' NULL', '') + ' NOT NULL'
                        else:
                            value = re.sub(r" DEFAULT ('(?:[^']|'')*'|[^ ]+)", '', value)
                        table['columns'][column] = value
                    else:
                        raise ValueError((path.name, operation))
            elif m := re.fullmatch(r'CREATE (UNIQUE )?INDEX (?:IF NOT EXISTS )?(\w+) ON (\w+) ?(.*)', sql):
                unique, name, table, definition = m.groups()
                indexes[name] = dict(table=table, unique=bool(unique), definition=definition)
            elif m := re.fullmatch(r'DROP INDEX (?:IF EXISTS )?(\w+)', sql):
                indexes.pop(m[1], None)
            elif sql.startswith(('CREATE TEMP TABLE ', 'CREATE FUNCTION ', 'CREATE TRIGGER ', 'INSERT ', 'UPDATE ', 'DELETE ', 'WITH ', 'DO ')):
                pass
            else:
                raise ValueError((path.name, sql[:200]))
    return tables, indexes, migrations


def metadata(name, table):
    primary, unique, foreign, checks = [], [], [], []
    for column, body in table['columns'].items():
        if 'PRIMARY KEY' in body:
            primary.append(column)
        if re.search(r'\bUNIQUE\b', body):
            unique.append(f'UNIQUE ({column})')
        if m := re.search(r'REFERENCES (\w+)\(([^)]+)\)(?: ON DELETE (CASCADE|RESTRICT|SET NULL|NO ACTION))?', body):
            foreign.append(dict(columns=[column], parent=m[1], targets=[c.strip() for c in m[2].split(',')], delete=m[3] or 'NO ACTION'))
        if 'CHECK ' in body:
            check = body[body.index('CHECK '):]
            # SET NOT NULL may have been appended after an inline CHECK.
            checks.append(f'{column}: ' + re.sub(r' NOT NULL$', '', check))
    for constraint in table['constraints']:
        text = re.sub(r'^CONSTRAINT \w+ ', '', constraint)
        if text.startswith('PRIMARY KEY'):
            primary.extend(c.strip() for c in re.search(r'\(([^)]+)\)', text)[1].split(','))
        elif text.startswith('UNIQUE'):
            unique.append(constraint)
        elif text.startswith('CHECK'):
            checks.append(constraint)
        elif m := re.fullmatch(r'FOREIGN KEY \(([^)]+)\) REFERENCES (\w+)\(([^)]+)\)(?: ON DELETE (CASCADE|RESTRICT|SET NULL|NO ACTION))?', text):
            foreign.append(dict(columns=[c.strip() for c in m[1].split(',')], parent=m[2], targets=[c.strip() for c in m[3].split(',')], delete=m[4] or 'NO ACTION'))
        else:
            raise ValueError((name, constraint))
    return dict(primary=primary, unique=unique, foreign=foreign, checks=checks)


GROUPS = [
    ('Tài khoản và hạn mức', '#E8F0FE', ['users', 'tasks', 'feature_usage_counters']),
    ('Danh mục và bản dịch', '#E8F5E9', ['languages', 'levels', 'level_translations', 'topics', 'topic_translations', 'channels']),
    ('Video và nội dung học', '#FFF3E0', ['videos', 'video_topics', 'video_captions', 'caption_translations', 'video_summaries', 'video_quizzes', 'video_quiz_options', 'video_dictionary_entries']),
    ('Thư viện và tiến độ', '#E0F7FA', ['user_videos', 'user_watch_later', 'user_watch_history', 'dictation_progress']),
    ('Từ điển và từ vựng', '#F3E5F5', ['dictionary', 'vocab_sets', 'user_vocabularies']),
    ('Luyện phát âm', '#FCE4EC', ['shadowing_attempts', 'shadowing_word_results']),
    ('Mua hàng và thuê bao', '#FFFDE7', ['user_subscriptions', 'iap_receipts', 'iap_webhook_events']),
]


def nullable(table, column, meta):
    body = table['columns'][column]
    return column not in meta['primary'] and 'NOT NULL' not in body


def render(filename, title, included, tables, indexes, metas, migrations):
    lines = [f'@startuml {Path(filename).stem}', 'title ' + title,
             "' Nguồn: migrations/*.up.sql, theo thứ tự tên; không truy cập database đang chạy.",
             f"' Migration cuối: {migrations[-1].name}",
             'left to right direction', 'hide methods', 'hide circle',
             'skinparam classAttributeIconSize 0', 'skinparam shadowing false',
             'skinparam packageStyle rectangle', 'skinparam defaultFontName Arial',
             'skinparam defaultFontSize 12', 'skinparam nodesep 50', 'skinparam ranksep 80',
             'skinparam linetype polyline', 'skinparam wrapWidth 350', '']
    for group, color, names in GROUPS:
        selected = [n for n in names if n in included]
        if not selected:
            continue
        lines.append(f'package "{group}" {color} {{')
        for name in selected:
            table, meta = tables[name], metas[name]
            foreign_columns = {c for fk in meta['foreign'] for c in fk['columns']}
            lines.append(f'  class "{name}" as {name} <<table>> {{')
            for column, body in table['columns'].items():
                kind = re.match(r'\w+(?:\([\d,]+\))?', body)[0]
                tags = []
                if column in meta['primary']:
                    tags.append('PK')
                if column in foreign_columns:
                    tags.append('FK')
                if 'GENERATED ALWAYS AS IDENTITY' in body:
                    tags.append('IDENTITY')
                if re.search(r'\bUNIQUE\b', body):
                    tags.append('UQ')
                flags = ', '.join(tags)
                suffix = f' <<{flags}>>' if flags else ''
                null = 'NULL' if nullable(table, column, meta) else 'NOT NULL'
                default = re.search(r"DEFAULT ('(?:[^']|'')*'|[\w]+\(\)|[\w]+)", body)
                value = f' = {default[1]}' if default else ''
                lines.append(f'    {{field}} {column} : {kind}{suffix} [{null}]{value}')
            lines.append('    -- Khóa và ràng buộc --')
            lines.append('    {field} PK (' + ', '.join(meta['primary']) + ')')
            for constraint in meta['unique'] + meta['checks']:
                constraint = re.sub(r'^CONSTRAINT (\w+) ', r'\1: ', constraint)
                lines.append('    {field} ' + constraint)
            own_indexes = [(n, idx) for n, idx in indexes.items() if idx['table'] == name]
            if own_indexes:
                lines.append('    -- Chỉ mục bổ sung --')
                for idx_name, idx in own_indexes:
                    label = 'UNIQUE INDEX' if idx['unique'] else 'INDEX'
                    lines.append(f"    {{field}} {label} {idx_name} {idx['definition']}")
            lines.append('  }')
        lines.extend(['}', ''])
    for child in included:
        for fk in metas[child]['foreign']:
            if fk['parent'] not in included:
                continue
            optional = any(nullable(tables[child], c, metas[child]) for c in fk['columns'])
            parent_cardinality = '0..1' if optional else '1'
            columns, targets = ', '.join(fk['columns']), ', '.join(fk['targets'])
            lines.append(f'{fk["parent"]} "{parent_cardinality}" <-- "0..*" {child} : {columns} -> ({targets})\\nON DELETE {fk["delete"]}')
    if 'video_captions' in included and 'video_summaries' in included:
        lines.extend(['', 'note bottom of video_captions',
                      '  Trigger AFTER INSERT / UPDATE / DELETE:',
                      '  invalidate_video_learning_content() xóa nội dung',
                      '  video_summaries, video_quizzes, video_dictionary_entries',
                      '  của COALESCE(NEW.video_id, OLD.video_id).', 'end note'])
    if 'iap_webhook_events' in included:
        lines.extend(['', 'note bottom of iap_webhook_events',
                      '  Inbox chống xử lý trùng webhook Apple/Google.',
                      '  Không có FK tới users, receipts hoặc subscriptions.', 'end note'])
    lines.extend(['', 'legend left', '  Một class tương ứng một bảng PostgreSQL.',
                  '  PK: khóa chính; FK: khóa ngoại; UQ: duy nhất.',
                  '  IDENTITY: GENERATED ALWAYS AS IDENTITY.',
                  '  [NULL] / [NOT NULL]: khả năng nhận giá trị NULL.',
                  '  Mỗi mũi tên là một FK thực tế, kể cả FK ghép.',
                  '  1 / 0..1: số bản ghi cha cho mỗi bản ghi con.',
                  '  0..*: số bản ghi con cho mỗi bản ghi cha.',
                  '  ON DELETE là hành vi xóa ở database.',
                  '  NO ACTION là mặc định khi SQL không ghi ON DELETE.',
                  '  UNIQUE NULLS NOT DISTINCT: NULL được coi là bằng nhau.',
                  '  Phần chỉ mục bổ sung không lặp lại index tự sinh bởi PK/UQ.',
                  'endlegend', '@enduml', ''])
    (OUT / filename).write_text('\n'.join(lines), encoding='utf-8')


def main():
    tables, indexes, migrations = load_schema()
    assert set(tables) == {n for _, _, names in GROUPS for n in names}
    metas = {name: metadata(name, table) for name, table in tables.items()}
    for child, meta in metas.items():
        assert meta['primary'], child
        for fk in meta['foreign']:
            assert set(fk['columns']) <= set(tables[child]['columns'])
            assert set(fk['targets']) <= set(tables[fk['parent']]['columns'])
    views = [
        ('database-class-diagram.puml', 'Database class diagram — go-clean-template', list(tables)),
        ('01-users-catalog.puml', 'Tài khoản, danh mục và hạn mức', ['users', 'tasks', 'feature_usage_counters', 'languages', 'levels', 'level_translations', 'topics', 'topic_translations', 'channels']),
        ('02-video-learning.puml', 'Video, phụ đề và nội dung học', ['languages', 'levels', 'channels', 'topics', 'videos', 'video_topics', 'video_captions', 'caption_translations', 'video_summaries', 'video_quizzes', 'video_quiz_options', 'video_dictionary_entries', 'dictionary']),
        ('03-library-shadowing.puml', 'Thư viện, tiến độ và luyện phát âm', ['users', 'videos', 'video_captions', 'user_videos', 'user_watch_later', 'user_watch_history', 'dictation_progress', 'shadowing_attempts', 'shadowing_word_results']),
        ('04-vocabulary.puml', 'Từ điển và từ vựng cá nhân', ['users', 'languages', 'video_captions', 'dictionary', 'vocab_sets', 'user_vocabularies']),
        ('05-iap.puml', 'Mua hàng trong ứng dụng và thuê bao', ['users', 'user_subscriptions', 'iap_receipts', 'iap_webhook_events']),
    ]
    for filename, title, included in views:
        render(filename, title, included, tables, indexes, metas, migrations)
    print(f'{len(migrations)} migrations; {len(tables)} tables; '
          f'{sum(len(t["columns"]) for t in tables.values())} columns; '
          f'{sum(len(m["foreign"]) for m in metas.values())} foreign keys; '
          f'{len(indexes)} explicit indexes; {len(views)} diagrams')


if __name__ == '__main__':
    main()
