#!/bin/bash
reso_addr='registry.cn-hangzhou.aliyuncs.com/my-imsystem/social-rpc-dev'
tag='latest'

# pod_ip="8.138.230.142"

container_name="my-imsystem-social-rpc-test"

docker stop ${container_name}

docker rm ${container_name}

# docker rmi ${reso_addr}:${tag}

# docker pull ${reso_addr}:${tag}


# 如果需要指定配置文件的
docker run -p 8082:8082 --network my_imsystem_my-imsystem --name=${container_name} -d ${reso_addr}:${tag}