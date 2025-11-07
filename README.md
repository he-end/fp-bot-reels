This BOT using developer META or bussiness META. Make sure you have it.
watch this video, [how to get APP ID and SECRETS KEYS](https://www.youtube.com/watch?v=QO6gDp5C7Zs) and [how to get USER SYSTEM TOKEN](https://www.youtube.com/watch?v=bnFtFFllkoM).
The `USER SYSTEM` is user who has control over all pages, and uses his token to manage posts.

      And for get content/scrapping, for now. therefor, we using APIFY to get it.
      We stil develop for scrappig without third party.


* ### create APIFY account, and get the TOKEN. [APIFY](https://console.apify.com/sign-up).
* ### on root diretory prorgam, you can run :
```
$ ./build
 ```
* ### it will build / create a binary file according to your system architecture. the file is 
#### describe of file binary :

      $ setup
      $ mybot-reels
      $ options


* `setup` to setup your requirement to run your BOT.

* `mybot-reels` to run your BOT if your requerements is completed.


* `options` to run any option :

### `$ options` : 

      mybot-reels ─╼ ./options 
        -add_tags
              --add_tags or -at. used for add tags in every post.
        -at
              --add_tags or -at. used for add tags in every post.
        -change_url
              --change_url or -cu. used for change target url instagram that used to content.
        -cu
              --change_url or -cu. used for change target url instagram that used to content.
        -d    --delete_page or -d. used for delete page from bot program.
        -delete_page
              --delete_page or -d. used for delete page from bot program.

