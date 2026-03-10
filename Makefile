user-rpc-dev:
	@make -f deploy/makefile/user-rpc.mk release-test

user-api-dev:
	@make -f deploy/makefile/user-api.mk release-test

social-rpc-dev:
	@make -f deploy/makefile/social-rpc.mk release-test

social-api-dev:
	@make -f deploy/makefile/social-api.mk release-test

im-ws-dev:
	@make -f deploy/makefile/im-ws.mk release-test

im-rpc-dev:
	@make -f deploy/makefile/im-rpc.mk release-test

im-api-dev:
	@make -f deploy/makefile/im-api.mk release-test

task-mq-dev:
	@make -f deploy/makefile/task-mq.mk release-test


release-test: user-rpc-dev user-api-dev social-rpc-dev social-api-dev  im-ws-dev im-rpc-dev im-api-dev task-mq-dev

install-server:
	cd ./deploy/script && chmod +x release-test.sh && ./release-test.sh

install-server-user-rpc:
	cd ./deploy/script && chmod +x user-rpc-test.sh && ./user-rpc-test.sh
