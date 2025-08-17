FROM public.ecr.aws/lambda/provided:al2

# Copy the binary
COPY bootstrap ${LAMBDA_RUNTIME_DIR}

# Set the CMD to your handler
CMD [ "bootstrap" ]