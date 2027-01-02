# API documentation format

- Name/Purpose/Description of API

```
/path/to/endpoint METHOD
---
Request body, for example:
{
    "field": type
}
---
Successfull request's response body, for example:
{
    "field": type
}
---
Required user role, for example "student+" means "student and all above"
```
Additional description and notes if needed

# API

## Service

- Ping

```
/api/v1/srv/ping GET
---
none
---
{
    "status": "pong"
}
---
any
```
An authentication is not required.

## Authentication

- Login into account

```
/api/v1/auth/login POST
---
{
    "email": string,
    "password": string
}
---
{
    "account_id": string,
    "name": string,
    "role": string
}
---
any
```
If a TOTP authentication is required, an HTTP-only cookie with the TOTP attempt ID will be set and the response body will be empty.

- Logout from account

```
/api/v1/auth/logout POST
---
none
---
none
---
any
```

- Confirm TOTP

```
/api/v1/auth/login_with_totp POST
---
{
    "code": string
}
---
{
    "account_id": string,
    "name": string,
    "role": string
}
---
any
```

- Initialise TOTP setup

```
/api/v1/auth/totp/setup/init
---
none
---
{
    "totp_secret": string
}
---
any
```
A TOTP is considered not confirmed until a successful TOTP confirmation is done.

- Confirm TOTP setup

```
/api/v1/auth/totp/setup/confirm
---
{
    "totp_code": string
}
---
none
---
any
```

## Courses: general

- Get courses for currently authenticated account (paged)

```
/api/v1/course/get/paged?page_number={int}&page_size={int} GET
---
none
---
{
    "courses": array[{
        "course_id": string,
        "title": string,
        "keywords": array[string],
        "starts_at": string,
        "ends_at": string,      // Optional
        "account_score": int,   // Optional
        "total_score": int      // Optional
    }],
    "current_page": int,
    "total_pages": int
}
---
student
```

## Courses: management

- Add course

```
/api/v1/admin/course/add PUT
---
{
    "title": string,
    "description": string,
    "keywords": array[string],
    "starts_at": string,
    "ends_at": string,                  // Optional
}
---
{
    "course_id": string
}
---
moderator+
```

- Get course details by ID

```
/api/v1/course/{id}/get GET
---
none
---
{
    "title": string,
    "description": string,
    "keywords": array[string],
    "starts_at": string,
    "ends_at": string,
}
---
student+
```

Course can only be fetched, if actor is either: participant of course, assigned course manager, moderator or administrator.

- Get courses (paged)

```
/api/v1/course/get/paged?page_number={int}&page_limit={int} GET
---
none
---
{
    "courses": array[{
        "id": string
        "title": string,
        "description": string,
        "keywords": array[string],
        "starts_at": string,
        "ends_at": string,
    }],
    "current_page": int,
    "total_pages": int
}
---
student+
```

Only courses that actor has access to are fetched (see get course details by ID).

- Modify course

```
/api/v1/admin/course/{id}/modify PATCH
---
{
    "title": string,                    // Optional
    "description": string,              // Optional
    "keywords": array[string],          // Optional
    "starts_at": string,                // Optional
    "ends_at": string,                  // Optional
}
---
none
---
moderator+
```

At least one field must be presented, only provided fields will be modified.

- Remove course

```
/api/v1/admin/course/{id}/remove DELETE
---
none
---
none
---
moderator+
```

- Add participants to course

```
/api/v1/admin/course/{id}/participants/add PUT
---
{
    "accounts_ids": array[string]
}
---
none
---
moderator+
```

Only elegible actors can access course participants (see get course by id).

- Get students from course (paged)

```
/api/v1/admin/course/{id}/participants/get/paged?page_number={int}&page_size={int} GET
---
none
---
{
    "accounts": [{
        "id": string,
        "name": string,
        "email_address": string
    }],
    "current_page": int,
    "total_pages": int
}
---
student+
```

- Remove participants from course

```
/api/v1/admin/course/{id}/participants/remove DELETE
---
{
    "accounts_ids": array[string]
}
---
none
---
moderator+
```

- Add managers to course

```
/api/v1/admin/course/{id}/managers/add PUT
---
{
    "accounts_ids": array[string]
}
---
none
---
moderator+
```

- Get managers from course (paged)

```
/api/v1/admin/course/{id}/managers/get/paged?page_number={int}&page_size={int} GET
---
none
---
{
    "accounts": [{
        "id": string,
        "name": string,
        "email_address": string
    }],
    "current_page": int,
    "total_pages": int
}
---
student+
```

- Remove managers from course

```
/api/v1/admin/course/{id}/managers/remove DELETE
---
{
    "accounts_ids": array[string]
}
---
none
---
moderator+
```

## Tasks: general

- Get tasks in course (paged)

```
/api/v1/course/{course_id}/task/get/paged?page_number={int}&page_size={int} GET
---
none
---
{
    "tasks": array[{
        "id": string,
        "title": string,
        "visible": bool,            // Not presented if account role is student
        "starts_at": string,
        "ends_at": string,          // Optional
        "max_session_time": integer // Seconds. Optional
    }],
    "current_page": int,
    "total_pages": int
}
---
student+
```

Students receive only visible courses.

## Tasks: live sessions

- Start live session for task

```
/api/v1/task/{id}/live/start POST
---
none
---
none
---
student
```

- End live session for task

```
/api/v1/task/{id}/live/end POST
---
none
---
none
---
student
```

## Tasks: management

- Add task to course

```
/api/v1/task/add PUT
---
{
    "title": string,
    "visible": bool,
    "starts_at": string,
    "ends_at": string,          // Optional
    "max_session_time": int,    // Seconds. Optional
    "course_id": string
}
---
{
    "task_id": string
}
---
course_manager+
```

- Modify task metadata in course

```
/api/v1/task/{id}/modify PATCH
---
{
    "title": string,        // Optional
    "visible" bool,         // Optional
    "starts_at": string,    // Optional
    "ends_at": string,      // Optional
    "max_session_time": int // Optional
}
---
```

At least one field must be presented, only provided fields will be modified.

- Remove task from course

```
/api/v1/task/{id}/remove DELETE
---
none
---
none
---
course_manager+
```

- Restore task to course

```
/api/v1/task/{id}/restore POST
---
none
---
none
---
course_manager+
```

## Tasks-Questions: general

- Get questions in task (paged)

```
/api/v1/task/{id}/question/get?page_number={int}&page_size={int}
---
none
---
{
    "questions": array[{

    }],
    "current_page": int,
    "total_pages": int
}
---
student+
```

- Send answer to question

```
/api/v1/question/{id}/answer/send
---
See QTJO answer content submission format in Annex
---
none
---
student
```

## Tasks-Questions: management

- Add question to task

- Modify question in task

- Remove question from task

- Restore question in task

## Forum: threads

## Forum: messages

## Accounts

- Add account

```
/api/v1/admin/account/add PUT
---
{
    "role": string,
    "name": string,
    "email_address": string,
    "password": string
}
---
{
    "account_id": string
}
---
moderator+
```

Account can create only accounts with lower role. In other worlds, moderators cannot create new moderators and administrator cannot create new administrators.

- Get account details by ID

```
/api/v1/account/{id}/get
---
none
---
{
    "role": string,
    "name": string,
    "email_address": string
}
---
student+
```

- Modify account

```
/api/v1/admin/account/{id}/modify PATCH
---
none
---
{
    "role": string,
    "name": string,
    "email_address": string,
    "password": string
}
---
moderator+
```

- Get accounts (paged)

```
/api/v1/admin/account/get/paged?page_number={int}&page_size={int}&order_by={string}&order_desc={bool}&filter_by={string}&filter_value={string} GET
---
none
---
{
    "accounts": [{
        "id": string,
        "name": string,
        "email_address": string
    }],
    "current_page": int,
    "total_pages": int,
    "total_count": int
}
---
moderator+
```

- Self-modify account

```
/api/v1/account/modify PATCH
---
none
---
{
    "name": string,
    "email_address": string,
    "password": string
}
---
student+
```

- Remove account

```
/api/v1/admin/account/{id}/remove DELETE
---
none
---
none
---
moderator+
```

Moderators cannot remove moderators and administrators.

- Restore account

```
/api/v1/admin/account/{id}/restore POST
---
none
---
none
---
moderator+
```

## Files

## Notifications

# Annex

- Question Task JSON Object (QTJO)

```
{
    "type": string, // See QTJO types
    "seq": array[
        {
            "type": string, // See QTJO sequence element types
            "content": string
        }
    ],
    "answer": object // See QTJO answer content
}
```

- QTJO types

```
1. inform
    A simple markdown text with images, non-interactive

2. qa_single
    Questions with predefined answers and a single possible selection

3. qa_multi
    Questions with predefined ansewrs and multiple possible selections

4. qa_write
    Questions with freewrite markdown answers

5. qa_file
    Questions with file(s) submissions as an answer
```

- QTJO sequence element types

```
1. markdown
    Markdown text (tables are supported as well)
2. file
    Any files
3. image
    Images as content. Images added as file will not be displayed
```

- QTJO content format

<!-- TODO: REMAKE TO TABLE -->

If QTJO type is inform, answer_content is not present.

If QTJO type is qa_single, answer content contains an array of answers each with display text and internal value:

```
{
    "content": array[{
        "value": string,
        display": string
    }]
}
```

If QTJO type is qa_multi, answer content contains an array of answer each with display text and internal value (currently identical to qa_single):

```
{
    "content": array[{
        "value": string,
        "display": string
    }]
}
```

If QTJO type is qa_write, answer_content is not present.

If QTJO type is qa_file, answer_content is not present.


- QTJO answer submission format

<!-- TODO: REMAKE TO TABLE -->

If QTJO type is inform, answer submission is not expected (why would you?).

If QTJO type is qa_single, answer contains only value from QTJO content:

```
{
    "answer": string
}
```

If QTJO type is qa_multi, answer contains one or more values from QTJO content:
```
{
    "answer": array[string]
}
```

If QTJO type is qa_write, answer contains text string in Markdown format:
```
{
    "answer": string
}
```

If QTJO type is qa_file, file must be sent in standard HTTP way
