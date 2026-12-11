TODO: add description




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

## Accounts

## Courses: general
- Get all courses for account
```
/v1/course/get/all
---
none
---
array[{
    "course_id": string,
    "title": string,
    "keywords": array[string],
    "started_at": string,
    "ended_at": string,
    "account_score": int,
    "total_score": int
}]
---
student
```
- Get specific course for account
```
/v1/course/get/{id}
---
none
---
{
    "course_id": string,
    "title": string,
    "keywords": array[string],
    "started_at": string,
    "ended_at": string,
    "account_score": int,
    "total_score": int
}
---
student
```

## Courses: management

## Tasks: general

## Tasks: live sessions

## Tasks: management

## Forum: threads

## Forum: messages

## Files

## Notifications

## Administration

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

- QTJO answer content

If QTJO type is inform, answer_content is not present.

If QTJO type is qa_single, answer content contains an array of answers each with display text and internal value:

```
{
    "answer_content": array[{
            "value": string,
            "display": string
    }]
}
```

If QTJO type is qa_multi, answer content contains an array of answer each with display text and internal value (currently identical to qa_single):

```
{
    "answer_content": array[{
            "value": string,
            "display": string
    }]
}
```

If QTJO type is qa_write, answer_content is not present.

If QTJO type is qa_file, answer_content is not present.
